# Day2: Go（net/http + AWS SDK for Go v2）で S3 アップローダー API を作る

## 自分のまとめ

- s3を使ったcrud apiの作成。
- s3のパスにはvirtual-hostedとpathの二種類があり、aws側ではvirtualを推奨しているが、localstack等ではpathが必要になる場合がある。そのためUsePathStyleにしてs3とローカルのパスの食い違いを統一した。
- s3単体だけでもファイルの受け渡し等もできるがDynamoDBなどを使用することで、検索や一覧表示等にも利用できる。具体的にはs3はファイルの衝突を防ぐためにuuidをキーとして保存して、DynamoDBからメタデータ等を元に取得することで、より高度なファイルの受け渡し等ができるようになる

## 作った API

バケットは `day02-uploader`。ファイルは `uploads/` プレフィックスの下に置く。

| API | 使った S3 の操作 | Day1 の CLI |
| --- | --- | --- |
| `GET /files` | `ListObjectsV2` | `aws s3api list-objects-v2` |
| `POST /files` | `transfermanager` の `UploadObject`（小さいファイルなら内部で `PutObject` 1回） | `aws s3api put-object` |
| `GET /files/{id}` | `GetObject` | `aws s3api get-object` |
| `DELETE /files/{id}` | `DeleteObject` | `aws s3api delete-object` |

```bash
go run .
curl -F "file=@./notes/test.json" localhost:8080/files
curl -i localhost:8080/files
curl -i localhost:8080/files/test.json
curl -i -X DELETE localhost:8080/files/test.json
```

## SDK を LocalStack につなぐ

| 項目 | CLI での渡し方 | SDK での渡し方 |
| --- | --- | --- |
| 送り先 | `--endpoint-url` / プロファイルの `endpoint_url` | `s3.Options` の `BaseEndpoint` |
| 認証情報・リージョン | `AWS_PROFILE=localstack` | `config.LoadDefaultConfig` がそのまま読む（環境変数 → `~/.aws` の順に探す） |
| バケット名の位置 | （CLI 側で処理） | `UsePathStyle = true` |

- `BaseEndpoint` なし → 本物の AWS に送られ、`InvalidAccessKeyId`（403）。キー `test` を AWS が知らないので、**認証**の段階で弾かれる
- `UsePathStyle` なし → `day02-uploader.localstack` というホスト名を引きにいき `no such host`。パス形式なら `localstack:4566/day02-uploader/...` でホスト名は `localstack` のまま
- devcontainer の中で動かしているので、ホスト名は `localhost` ではなく compose のサービス名 `localstack`
- 認証情報をコードに直書きしない。Lambda では実行ロールの一時的な認証情報が環境変数に入り、`LoadDefaultConfig` がそれを拾うので、同じコードがそのまま動く。`WithCredentialsProvider` で明示するとそちらが優先され、ロールが使われない

## つまずいたところ

1. **`"/"` のパターンが全パスにマッチした**
   `/` で終わるパターンは「そのパスで始まるもの全部」。`/` ちょうどだけにするには `"GET /{$}"`。メソッドを付けると、違うメソッドは 405（`Allow` には `HEAD` も入る）
2. **`ListenAndServe` の戻り値を見ていなかった**
   ポートが使用中で失敗しても、何も表示されずに終わっていた。`log.Fatalln(err)` で `bind: address already in use` が見えるようになった
3. **`fmt.Println` でレスポンスが空だった**
   標準出力に出ていた。`fmt.Fprintln(w, ...)` で `ResponseWriter` に書く。どちらも `io.Writer` を満たすので同じ関数に渡せる
4. **一覧の先頭に `null` の要素が入った**
   `make([]T, n)` は「中身 n 件」のスライスを作るので、`append` するとその後ろに足される。場所だけ確保するなら `make([]T, 0, n)`
5. **ハンドラーの中で `log.Fatalf` を使っていた**
   リクエスト1回の失敗でサーバーごと落ちる。`http.Error` でステータスコードを返して `return` する
6. **エラーを全部 404 にしていた**
   `errors.As` で `*types.NoSuchBucket` / `*types.NoSuchKey` だけを 404 にし、それ以外は 500。元のエラーは利用者には返さず、サーバーのログに出す
7. **キーを `"uploads"` 固定にしていた**
   すべてのアップロードが同じオブジェクトを上書きしていた。`"uploads/" + ファイル名` に修正
8. **204 に本文を付けていた**
   204 No Content は本文を返さない。書いても Go が捨てる

## 確認したこと

- **上書きの防止**: `IfNoneMatch: "*"` を付けると、同じキーがあるとき `PreconditionFailed`（412）になる（LocalStack でも確認）。バケットの設定ではなく、リクエストごとのヘッダー。API としては 409 Conflict を返すのが合う
- 「先にあるか確認してからアップロード」では、同時に2人が来ると両方が「まだない」と判断して上書きが起きる。確認と書き込みを S3 側で1回の操作にしてくれるのが条件付き書き込み
- **削除は冪等**: 存在しないキーを `DeleteObject` してもエラーにならない。何回やっても結果が同じなので、失敗が不安なときに再送できる
- **マルチパートアップロード**: 1つのオブジェクトを複数のパートに分けて送り、S3 側で1つに戻す。並列で送れて、失敗したパートだけやり直せる。5GB を超えるファイルはマルチパートが必要
- **ダウンロード**: JSON に包まず、`ContentType` をヘッダーに入れて `io.Copy` で `Body` をそのまま流す。`io.ReadAll` はファイル全体をメモリに載せる
- UUID をキーにすると元のファイル名が消える。Metadata に持たせる手もあるが、`ListObjectsV2` には Metadata が含まれないので、一覧や検索に使う情報は DynamoDB に持たせる

## LocalStack と本番 AWS の違いメモ

- 本番では仮想ホスト形式が推奨。本番に向けるときは `BaseEndpoint` と `UsePathStyle` を外す
- 本番の Lambda では `~/.aws` はなく、実行ロールの権限ポリシーに `s3:ListBucket` / `s3:GetObject` / `s3:PutObject` / `s3:DeleteObject` がないと `AccessDenied` になる

## 片付け

```bash
aws s3 rm s3://day02-uploader/ --recursive
aws s3 rb s3://day02-uploader
```

## 参考ドキュメント

- [Go: net/http の ServeMux（パターンの書き方）](https://pkg.go.dev/net/http#ServeMux)
- [AWS SDK for Go v2: 設定と認証情報の読み込み](https://docs.aws.amazon.com/sdk-for-go/v2/developer-guide/configure-gosdk.html)
- [AWS SDK for Go v2: s3 パッケージ](https://pkg.go.dev/github.com/aws/aws-sdk-go-v2/service/s3)
- [S3: 仮想ホスト形式とパス形式](https://docs.aws.amazon.com/AmazonS3/latest/userguide/VirtualHosting.html)
- [S3: 条件付き書き込み](https://docs.aws.amazon.com/AmazonS3/latest/userguide/conditional-writes.html)
- [S3: マルチパートアップロード](https://docs.aws.amazon.com/AmazonS3/latest/userguide/mpuoverview.html)
