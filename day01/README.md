# Day1: STS で「自分は誰か」を確認する / S3 バケット名のルール

## 自分のまとめ

- AWS を操作するうえで、プロファイル（`~/.aws/credentials` / `~/.aws/config`）の設定まわりを学んだ
- STS の `get-caller-identity` で、**いまの認証情報で自分が誰として認証されているか**を確認できる
- これは「あなたは誰か」（**認証**）の話。「何をしてよいか」（**認可**）は、リクエストのたびに AWS がポリシー（IAM ポリシーやバケットポリシー）と照らし合わせて判断する
- ARN は特定のリソースを指す識別子

## 実行したコマンドと出力

```bash
aws sts get-caller-identity --profile localstack
```

```json
{
    "UserId": "AKIAIOSFODNN7EXAMPLE",
    "Account": "000000000000",
    "Arn": "arn:aws:iam::000000000000:root"
}
```

| 項目 | 意味 |
| --- | --- |
| `Account` | AWS アカウント ID（12桁） |
| `Arn` | 呼び出し元（caller）の ARN。ここではアカウント `000000000000` のルートユーザー |
| `UserId` | 呼び出し元の一意な識別子。**ただの名札で、これだけではリクエストできない** |

- 本人であることの証明には、アクセスキー ID とシークレットアクセスキーを使う。シークレットキーそのものは送られず、リクエストへの署名（Signature Version 4）に使われる
- `UserId` は本番と LocalStack で違う
  - 本番 AWS: root ならアカウント ID、IAM ユーザーなら `AIDA...`、ロールなら `AROA...:セッション名`
  - LocalStack: アクセスキーがそのまま出た

## ARN の形

```
arn:partition:service:region:account-id:resource
arn:aws:iam::000000000000:root
```

- IAM はグローバルなサービスなので `region` が空
- S3 バケットの ARN（`arn:aws:s3:::my-bucket`）は `region` も `account-id` も空。バケット名は**全リージョン・全アカウントで一意**なので、名前だけで特定できるから
- ARN は「どれか」を示すだけで、「誰が使えるか」（権限）は表さない

## S3 バケット名で試したこと

| 状況 | 結果 |
| --- | --- |
| us-east-1 で作成（`LocationConstraint` なし） | 成功 |
| ap-northeast-1 で `LocationConstraint` なし | `IllegalLocationConstraintException` |
| 同じアカウントで、別リージョンに同じ名前 | `BucketAlreadyOwnedByYou`（自分のアカウントがもう持っている） |
| 別アカウントで同じ名前 | `BucketAlreadyExists`（他のアカウントが使っている） |

- `LocationConstraint` を書かないと、バケットは us-east-1 に作るものとして扱われる。ap-northeast-1 に送ったリクエストの中身が「us-east-1 に作って」になって食い違い、エラーになった

## つまずいたところ

1. **`--endpoint-url` なしで本番 AWS に送っていた**
   `localstack2` プロファイルに送り先の設定がなく、`InvalidAccessKeyId` になった。エラーの段階（認証で弾かれている）と「LocalStack はどんなキーでも受け付けるはず」から、送り先が違うと気づけた。プロファイルに `endpoint_url` を設定すれば毎回書かなくて済む
2. **別アカウントのつもりが同じアカウントだった**
   2つのプロファイルが同じアクセスキーだった。LocalStack では、アクセスキーを12桁の数字（例: `111111111111`）にするとそれがアカウント ID になる
3. **`'NoneType' is not a container or iterable`**
   `An error occurred (XXX)` の形ではなく、CLI（Python）自身のエラー。`--debug` で見ると、サーバーは `BucketAlreadyExists` を返していたが `<Message />` が空で、CLI が処理しきれなかったと考えられる（LocalStack と CLI の組み合わせの問題。本番では通常のエラー表示になる）

## LocalStack と本番 AWS の違いメモ

- アカウント ID はデフォルトで `000000000000`。アクセスキーが12桁の数字なら、それがアカウント ID になる
- デフォルトでは IAM ポリシーをチェックしないので、どのキーでも基本的に何でもできる。本番では認証と認可の両方が必ずチェックされる
- 本番では root のアクセスキーを作るのは非推奨。ふだんは IAM ユーザーやロールを使う

## 参考ドキュメント

- [AWS CLI: 設定ファイルと認証情報ファイル](https://docs.aws.amazon.com/cli/latest/userguide/cli-configure-files.html)
- [AWS CLI: エンドポイントの設定](https://docs.aws.amazon.com/cli/latest/userguide/cli-configure-endpoints.html)
- [AWS CLI: aws configure set](https://docs.aws.amazon.com/cli/latest/reference/configure/set.html)
- [IAM: Amazon Resource Names (ARNs)](https://docs.aws.amazon.com/IAM/latest/UserGuide/reference-arns.html)
- [IAM: 一意の識別子](https://docs.aws.amazon.com/IAM/latest/UserGuide/reference_identifiers.html)
- [IAM: ルートユーザー](https://docs.aws.amazon.com/IAM/latest/UserGuide/id_root-user.html)
- [STS: GetCallerIdentity](https://docs.aws.amazon.com/STS/latest/APIReference/API_GetCallerIdentity.html)
- [S3: CreateBucket](https://docs.aws.amazon.com/AmazonS3/latest/API/API_CreateBucket.html)
- [S3: バケットの命名規則](https://docs.aws.amazon.com/AmazonS3/latest/userguide/bucketnamingrules.html)

---

# 演習2: IAM — Lambda 用のロールを作る

## 自分のまとめ

- **信頼ポリシー**は「誰がこのロールを借りることができるか」、**権限ポリシー**は「このロールで、どのリソースに対して、どのアクションが許可されているか」を示す
- IAM ユーザーはパスワードやアクセスキーといった**長期の認証情報**を持つ。ロールは長期の認証情報を持たず、引き受けた（AssumeRole）ときに STS から**期限付きの認証情報**が発行される。一時的なのは「権限」ではなく「認証情報」
- ロールは「入館証」のようなもの。信頼ポリシー＝誰が入館証を借りられるか、権限ポリシー＝その入館証でどの部屋に入れるか

## 実行したコマンド

### 1. ロールを作り、信頼ポリシーを直す

```bash
# 作成（最初は信頼ポリシーが誤っていた）
aws iam create-role --role-name sample-role --assume-role-policy-document '{...}'

# 信頼ポリシーだけを差し替える
aws iam update-assume-role-policy --role-name sample-role --policy-document '{"Version":"2012-10-17","Statement":[{"Effect":"Allow","Principal":{"Service":"lambda.amazonaws.com"},"Action":"sts:AssumeRole"}]}'
```

完成した信頼ポリシーは「**Lambda サービスが、このロールを引き受ける（sts:AssumeRole）ことを許可する**」という意味。

- Lambda 関数が動くとき、そこに人はいない。**Lambda サービス自身**がロールを引き受け、一時キーを関数の実行環境に渡す。だから関数のコードにアクセスキーを書かなくてよい
- Lambda はどのロールでも引き受けられるわけではない。信頼ポリシーに `lambda.amazonaws.com` があり、かつ関数作成時に `--role` で指定したロールだけ
- 引き受けてよいかを判断するのは Lambda ではなく、AWS（IAM / STS）側
- 信頼ポリシーに書けるのは「誰がロールになれるか」だけ。ロールになった後に何ができるかは、権限ポリシーで決まる

### 2. 権限ポリシー（インライン）を付ける

`policy/s3-sample-policy.json`:

```json
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Sid": "SampleS3ListRole",
      "Effect": "Allow",
      "Action": ["s3:ListBucket"],
      "Resource": "arn:aws:s3:::s3-demo-bucket"
    },
    {
      "Sid": "SampleS3DetailRole",
      "Effect": "Allow",
      "Action": ["s3:GetObject"],
      "Resource": "arn:aws:s3:::s3-demo-bucket/*"
    }
  ]
}
```

```bash
aws iam put-role-policy --role-name sample-role --policy-name s3-sample-policy-name --policy-document file://policy/s3-sample-policy.json
aws iam get-role-policy --role-name sample-role --policy-name s3-sample-policy-name
```

- 一覧（`s3:ListBucket`）は**バケットそのもの**の ARN、中身の取得（`s3:GetObject`）は**オブジェクト**の ARN（`バケット/*`）に対して許可する。だから Resource を分ける
- API 名と IAM のアクション名は一致しないことがある。一覧の API は `ListObjectsV2` だが、IAM のアクションは `s3:ListBucket`
- ファイルから渡すときは `file://` が必要。付けないと、ファイル名の文字列そのものが JSON として送られる

## つまずいたところ

1. **信頼ポリシーに権限ポリシーの中身を書いていた**
   `"Action": "lambda:*"` は「Lambda の操作を何でもしてよい」という権限の書き方。信頼ポリシーの Action は「ロールを引き受ける」= `sts:AssumeRole`
2. **Principal にアカウントの ARN を書いていた**
   `"AWS": "arn:aws:iam::000000000000:root"` は「そのアカウントの中の人が引き受けてよい」という意味で、人がロールを切り替えるときの形。サービスを指すときはキーが `"Service"` で、値は ARN ではなく `lambda.amazonaws.com` のような名前
3. **間違ったポリシーでもロールが作れてしまった**
   作成に成功しても、ポリシーが正しいとは限らない

## LocalStack と本番 AWS の違いメモ

- LocalStack は初期設定では、ポリシーの中身を**検証も強制もしない**。API の形が合っていれば受け付ける
- 本番では、たとえば `"Service"` にアカウントの ARN を書くと、作成時に `MalformedPolicyDocument`（Invalid principal）で弾かれる
- LocalStack でも `ENFORCE_IAM=1` を設定すると、権限チェックを有効にできる

## 参考ドキュメント

- [IAM ロール](https://docs.aws.amazon.com/ja_jp/IAM/latest/UserGuide/id_roles.html)
- [Lambda 実行ロール](https://docs.aws.amazon.com/ja_jp/lambda/latest/dg/lambda-intro-execution-role.html)
- [STS API リファレンス](https://docs.aws.amazon.com/STS/latest/APIReference/API_Operations.html)
- [Amazon S3 のアクション一覧](https://docs.aws.amazon.com/ja_jp/service-authorization/latest/reference/list_amazons3.html)
- [LocalStack: IAM Policy Enforcement](https://docs.localstack.cloud/user-guide/security-testing/iam-enforcement/)

---

# 演習3: S3 — バケット・オブジェクト・バージョニング

## 自分のまとめ

- S3 はクラウド上のオブジェクトストレージ。CLI には `aws s3`（高レベル）と `aws s3api`（API レベル）の2系統があり、より細かい操作ができるのが `s3api`。どちらも同じ S3 API を呼んでいる
- キーに `/` を含めるとフォルダのように見えるが、フォルダは実際には存在しない。一覧を取るときに S3 が `/` を区切り文字としてキーをまとめ、`CommonPrefixes` として返しているだけ
- バージョニングを有効にすると、一つのキー（オブジェクト）に対して複数の履歴（バージョン）を持てる

## aws s3 と aws s3api

| | `aws s3` | `aws s3api` |
| --- | --- | --- |
| 作り | 複数の API 呼び出しをまとめた便利コマンド | S3 の API 1つにコマンドが1つずつ対応 |
| 例 | `mb` / `cp` / `ls` / `rb` / `sync` | `create-bucket` / `put-object` / `list-objects-v2` / `put-bucket-versioning` |
| 得意なこと | 大きいファイルの自動マルチパート、`--recursive` でまとめて操作 | バケット設定の変更など、API の細かいパラメータを使う操作 |

- バケットの作成・削除はどちらでもできる。違いは「何ができるか」より「どういう単位で作られているか」
- バージョニングの設定はバケットの設定を変える API（`PutBucketVersioning`）なので、`aws s3` にはなく `s3api` を使う

## 実行したコマンド

### 1. バケットを作る

```bash
aws s3api create-bucket --bucket s3-demo-bucket --region ap-northeast-1 --create-bucket-configuration LocationConstraint=ap-northeast-1
aws s3 ls
```

- `--profile` を付けていないのは、`export AWS_PROFILE=localstack` を設定済みで、そのプロファイルに `endpoint_url = http://localhost:4566` があるから
- `AWS_PROFILE` が効くのはそのシェルの中だけ。新しいタブでは元に戻るので `echo $AWS_PROFILE` で確認する

### 2. notes/ 配下にアップロードして確認する

```bash
aws s3 cp notes/ s3://s3-demo-bucket/notes --recursive
aws s3 ls s3://s3-demo-bucket/notes --recursive
aws s3 cp s3://s3-demo-bucket/notes/test.json ./notes/test_copy.json
diff notes/test.json notes/test_copy.json   # 何も出なければ同じ
```

フォルダの正体を確かめる:

```bash
aws s3api list-objects-v2 --bucket s3-demo-bucket
aws s3api list-objects-v2 --bucket s3-demo-bucket --delimiter /
```

| | 区切り文字なし | `--delimiter /` |
| --- | --- | --- |
| `Contents` | `notes/test.json` と `test.json` の両方 | `test.json` だけ |
| `CommonPrefixes` | なし | `notes/` |

- オブジェクトのキー（名前）は `notes/test.json` という1本の文字列。`notes/` はその先頭部分（プレフィックス）で、オブジェクトではない
- `aws s3 ls` の `PRE notes/` という表示は、この `CommonPrefixes`
- 中身が同じ `notes/test.json` と `test.json` は ETag も同じだった。ETag はキーではなく中身から計算される（1回で送ったアップロードなら中身の MD5）ので、キーが違っても中身が同じなら同じ値になる

### 3. バージョニングを有効にして上書きする

```bash
aws s3api put-bucket-versioning --bucket s3-demo-bucket --versioning-configuration Status=Enabled
aws s3api get-bucket-versioning --bucket s3-demo-bucket   # "Status": "Enabled"

# 中身を変えて2回上書き
aws s3 cp ./notes/test.json s3://s3-demo-bucket/notes/test.json
aws s3 cp ./notes/test.json s3://s3-demo-bucket/notes/test.json

aws s3api list-object-versions --bucket s3-demo-bucket --prefix notes/
```

`notes/test.json` のバージョンが3つ:

| VersionId | IsLatest | 何か |
| --- | --- | --- |
| `U7_U45p...` | true | 2回目の上書き（最新） |
| `IGVzA5K...` | false | 1回目の上書き |
| `null` | false | バージョニングを有効にする前からあったもの |

- バージョニングを有効にする前から保存されていたオブジェクトは、`VersionId` が `null` になる
- `--prefix` を付けないと、ほかのキー（`test.json`）のバージョンも一覧に混ざる

## つまずいたところ

1. **バケット名のタイポ**
   `s3-demo--bucket`（ハイフン2つ）で作ってしまった。演習2の権限ポリシーは `s3-demo-bucket` を対象にしているので、名前が違うと権限が効かない。削除して作り直した
2. **`notes/` 配下ではなく直下にアップロードしていた**
   コピー先を `s3://s3-demo-bucket` にしていたため。`ls` の結果でキーを確認すれば気づける
3. **ダウンロード確認で直下の古いファイルを取っていた**
   `s3://s3-demo-bucket/test.json` を取っていた。不要なオブジェクトを先に消しておけば、エラーで気づける
4. **「プレフィックスを一つのオブジェクトとして扱っている」と考えていた**
   プレフィックスはオブジェクトではなく、キーの先頭部分。一覧のときにまとめて表示されるだけ

## LocalStack と本番 AWS の違いメモ

- LocalStack の `Location` は `http://<バケット名>.s3.localhost.localstack.cloud:4566/` になる。本番は `https://<バケット名>.s3.amazonaws.com/` などの形
- 本番のマネジメントコンソールで「フォルダを作成」すると、`notes/` という 0 バイトのオブジェクトが実際に作られる。フォルダに見えるものの正体は、これかプレフィックスのどちらか
- 本番では、us-east-1 以外のリージョンにバケットを作るとき `LocationConstraint` が必須

## 参考ドキュメント

- [AWS CLI: 高レベル (s3) コマンド](https://docs.aws.amazon.com/ja_jp/cli/latest/userguide/cli-services-s3-commands.html)
- [AWS CLI: API レベル (s3api) コマンド](https://docs.aws.amazon.com/ja_jp/cli/latest/userguide/cli-services-s3-apicommands.html)
- [S3: プレフィックスを使用したオブジェクトの整理](https://docs.aws.amazon.com/ja_jp/AmazonS3/latest/userguide/using-prefixes.html)
- [S3: ListObjectsV2](https://docs.aws.amazon.com/AmazonS3/latest/API/API_ListObjectsV2.html)
- [S3: バージョニング](https://docs.aws.amazon.com/ja_jp/AmazonS3/latest/userguide/Versioning.html)
- [S3: オブジェクトの整合性の確認（ETag）](https://docs.aws.amazon.com/ja_jp/AmazonS3/latest/userguide/checking-object-integrity.html)

---

# 演習4: DynamoDB — メモを保存するテーブル

## 自分のまとめ

- DynamoDB は2種類のプライマリキー（パーティションキーだけのシンプルなキー / パーティションキー＋ソートキーの複合キー）をサポートしていて、それをもとに CRUD 操作を行う
- 上書きを防ぐには、条件式の `attribute_not_exists` にプライマリキーとして設定している属性を指定する
- 全件を取得したいとき以外は、`query` を使う方が効率的にデータを取得できる

## キーの役割

| | 役割 |
| --- | --- |
| パーティションキー（HASH） | 値をハッシュ関数にかけた結果で、どのパーティション（物理的な記憶領域）に置くかが決まる |
| ソートキー（RANGE） | 同じパーティションキーの中で、この値の順に並べて保存される |

- 複合キーの場合は、`userId` + `createdAt` の組み合わせでユニークになる
- `query` ではパーティションキーを `=` で1つに指定する必要がある。どのパーティションを見に行けばよいかが分からないと探せないため
- キー以外の属性（`body` など）は `create-table` で定義しなくても、項目ごとに自由に持てる（スキーマレス）

## 実行したコマンド

### 1. テーブルを作る

テーブル名は `Day01Notes`（教材の `day01-notes` ではない）。`createdAt` は `YYYYMMDDhhmmss` 形式の数値（`N`）にした。

```bash
aws dynamodb create-table --table-name Day01Notes --cli-input-json file://tables/notes.json
```

```json
{
  "AttributeDefinitions": [
    { "AttributeName": "userId", "AttributeType": "S" },
    { "AttributeName": "createdAt", "AttributeType": "N" }
  ],
  "KeySchema": [
    { "AttributeName": "userId", "KeyType": "HASH" },
    { "AttributeName": "createdAt", "KeyType": "RANGE" }
  ],
  "BillingMode": "PAY_PER_REQUEST"
}
```

- ソートキーを文字列（ISO 8601 など）にしても、書式がそろっていれば辞書順＝時刻順になる。桁数やタイムゾーンがばらばらだと崩れる。数値でも秒とミリ秒が混ざると崩れる。どちらの型でも「書式（単位）を固定する」のがポイント

### 2. put-item と上書き

```bash
aws dynamodb put-item --table-name Day01Notes \
  --item '{"userId":{"S":"user01"}, "createdAt":{"N":"20261113235959"}, "body":{"S":"test01"}}'
```

- 数値（`N`）の値も JSON では文字列 `"20261113235959"` で渡す
- 同じプライマリキーで put すると、エラーにならず**項目が丸ごと置き換わる**（件数は増えない）。`body` を付けずに put し直すと `body` が消える

上書きを防ぐ条件付き put:

```bash
aws dynamodb put-item --table-name Day01Notes \
  --item '{"userId":{"S":"user02"}, "createdAt":{"N":"20261113235959"}, "body":{"S":"test01"}}' \
  --condition-expression "attribute_not_exists(userId)"
# 同じキーがあれば ConditionalCheckFailedException
```

- 条件式は「テーブル全体」ではなく「書き込み先と同じプライマリキーの項目」に対して評価される。同じ `userId` でも `createdAt` が違えば成功する
- そのため `attribute_not_exists(userId)` の1つで足りる（`AND attribute_not_exists(createdAt)` は不要）

一部の属性だけ変える update-item:

```bash
aws dynamodb update-item --table-name Day01Notes \
  --key '{"userId":{"S":"user04"}, "createdAt":{"N":"20261113235959"}}' \
  --update-expression "SET #attr = :val" \
  --expression-attribute-names '{"#attr":"body"}' \
  --expression-attribute-values '{":val":{"S":"updated-test"}}' \
  --return-values ALL_NEW
```

- put は項目を丸ごと置き換え、update は指定した属性だけを変える

### 3. query と scan

```bash
# user01 のメモだけを新しい順に
aws dynamodb query --table-name Day01Notes \
  --key-condition-expression "userId = :name" \
  --expression-attribute-values '{":name":{"S":"user01"}}' \
  --no-scan-index-forward

# 同じことを scan + フィルターで
aws dynamodb scan --table-name Day01Notes \
  --filter-expression "userId = :name" \
  --expression-attribute-values '{":name":{"S":"user01"}}'
```

テーブル全体9件のとき:

| | Count | ScannedCount | 並び順 |
| --- | --- | --- | --- |
| query | 5 | 5 | `--no-scan-index-forward` で降順（省略すると昇順） |
| scan | 5 | 9 | 保証されない |

- query は user01 のパーティションだけを読む。scan はテーブル全体を読んでから、フィルターで捨てている
- 読み取りの料金は `ScannedCount` 側（読んだ量）で決まる。フィルターで捨てた分も払う
- 1回で返るのは最大 1MB 分。超えると `LastEvaluatedKey` で続きを取り直す。フィルターは読んだ後にかかるので、`Count` が 0 でも続きがあることがある
- scan が昇順に見えたのは、データが少なく同じパーティション内がソートキー順だったから。順序が必要なら query を使う
- 小さいテーブルや全件を処理するバッチなら scan でも十分。問題は、テーブルが大きくなるほど（欲しい件数が同じでも）scan のコストと時間が増えていくこと（参考: [DynamoDB の Scan と Query のベンチマーク](https://dev.classmethod.jp/articles/dynamodb-scan-vs-query-benchmark/)）

## つまずいたところ

1. **パーティションキーを「シンプルなプライマリキー」と説明していた**
   それはプライマリキーの種類の話。パーティションキーの役割は、どのパーティションに置くかを決めること
2. **2人分ではなく1人分で5件入れていた**
   ほかのユーザーのデータがないと、query で絞り込めたかどうかを確かめられない
3. **put で新しく追加したつもりが、既存の項目を置き換えていた**
   `Count` が増えていないことで気づける
4. **キー以外の属性を「定義していないキー」と呼んでいた**
   `body` はキーではなく属性
5. **scan の結果を「昇順」と考えた**
   scan の並び順は保証されない

## LocalStack と本番 AWS の違いメモ

- LocalStack は `create-table` の直後から `"TableStatus": "ACTIVE"` になる。本番は最初 `CREATING` で、ACTIVE になるまで put できない。`aws dynamodb wait table-exists` で待つのが定番
- オンデマンドでも、LocalStack の出力には `ProvisionedThroughput`（0）が含まれていた

## 参考ドキュメント

- [DynamoDB のコアコンポーネント（プライマリキー）](https://docs.aws.amazon.com/ja_jp/amazondynamodb/latest/developerguide/HowItWorks.CoreComponents.html)
- [パーティションとデータ分散](https://docs.aws.amazon.com/ja_jp/amazondynamodb/latest/developerguide/HowItWorks.Partitions.html)
- [PutItem](https://docs.aws.amazon.com/ja_jp/amazondynamodb/latest/APIReference/API_PutItem.html)
- [条件式](https://docs.aws.amazon.com/ja_jp/amazondynamodb/latest/developerguide/Expressions.ConditionExpressions.html)
- [DynamoDB のスキャン](https://docs.aws.amazon.com/ja_jp/amazondynamodb/latest/developerguide/Scan.html)

---

# 演習5: Lambda — 関数を作って呼ぶ

## 自分のまとめ

- Lambda を使うと、Lambda 側が実行環境を用意して、指定された関数を実行する
- `--payload` で値を渡すと、ハンドラーの `event` にその値が入る
- AWS CLI v2 で `--payload` を指定するときは、基本的に `--cli-binary-format raw-in-base64-out` を付ける必要がある。v2 はバイナリ型の引数を base64 の文字列として受け取るため

## event と handler

- `event` は、ただの JSON オブジェクト。中身の形は「誰が呼んだか」で決まる（S3 トリガーなら `Records[0].s3...`、CLI の invoke なら `--payload` に書いた JSON そのもの）
- 実行環境は毎回作られるとは限らない。初回はつくるが（コールドスタート）、続けて呼ぶと使い回されることがある（ウォームスタート）
- `--handler codes/hello.handler` は、最後の `.` で2つに分かれる

| 部分 | 指しているもの |
| --- | --- |
| `codes/hello` | **zip を展開した中の**ファイルのパス（`codes/hello.mjs`、拡張子は書かない） |
| `handler` | そのファイルが export している関数の名前 |

- `fileb://codes/hello.zip` は **手元の Mac 上で** zip がどこにあるか。`--handler` のパスとは別物
- `.mjs` なら ES Modules（`export const handler = ...`）、`.js` なら（package.json の指定がなければ）CommonJS（`exports.handler = ...`）で書く

## 実行したコマンド

### 1. 関数を作る

```zsh
aws lambda create-function --function-name log-event \
  --zip-file fileb://codes/hello.zip \
  --handler hello.handler \
  --role arn:aws:iam::000000000000:role/sample-role \
  --runtime nodejs18.x

# 作成直後は "State": "Pending"、get-function で "Active" になったことを確認
aws lambda get-function --function-name log-event
```

### 2. handler を zip の中のパスに合わせる

zip の中に `codes/hello.mjs` というパスで入っていたため、handler を合わせた。

```zsh
aws lambda update-function-configuration --function-name log-event --handler codes/hello.handler
```

### 3. event をそのまま返すように直して更新し、invoke する

```js
export const handler = async (event, context) => {
  console.info("EVENT\n" + JSON.stringify(event, null, 2))
  return event
}
```

```zsh
aws lambda update-function-code --function-name log-event --zip-file fileb://codes/hello.zip
aws lambda invoke --function-name log-event outputfile.txt \
  --cli-binary-format raw-in-base64-out \
  --payload '{ "key": "value" }'

cat outputfile.txt
# {"key":"value"}
```

## invoke の結果の読み方

- `"StatusCode": 200` は「invoke という API の呼び出しが成功した」という意味。関数の中のエラーは `"FunctionError": "Unhandled"` のほうに出る
- エラーの中身（`errorType` / `errorMessage`）は、出力ファイル（`outputfile.txt`）に書かれる

## つまずいたところ

1. **`Error while creating lambda: Docker not available`**
   LocalStack は関数を別の Docker コンテナで動かすので、docker.sock のマウントが必要。詳しくは [notes/lambda-docker-troubleshooting.md](../notes/lambda-docker-troubleshooting.md)
2. **`export const handler async(...)` で `=` が抜けていた**
   invoke は 200 なのに `FunctionError: Unhandled` になった
3. **`Runtime.ImportModuleError: Cannot find module 'hello'`**
   リポジトリ直下から zip を作ったので、zip の中に `codes/hello.mjs` で入っていた。ランタイムは zip を展開した直下から `hello` を探すため、見つからなかった。原因を「`fileb://codes/...` を指定したから」と考えたが、それは手元のパスで関係ない。`unzip -l` で中身を確かめるのが早い
4. **途中で `exports.handler`（CommonJS）に変えた**
   `.mjs` では ES Modules の書き方にする必要がある
5. **`--cli-binary-format` を付けずに動いたと思った**
   実際には `InvalidRequestContentException: Could not parse payload into json` で失敗していた。invoke が失敗すると出力ファイルは書き換えられないので、`outputfile.txt` には前回成功したときの中身が残っていた
6. **`output = json` が `--payload` の解釈に関係すると考えた**
   `output` は結果の表示形式の設定。入力の解釈は `cli_binary_format` という別の設定

## LocalStack と本番 AWS の違いメモ

- LocalStack は関数を Docker コンテナで実行するので、ホストの docker.sock をマウントする必要がある。初回の invoke はイメージの取得で時間がかかることがある
- `nodejs18.x` は、本番 AWS ではサポートが終了したランタイム。LocalStack では動くが、本番では `nodejs20.x` 以上を使う
- invoke の `LogResult` は、LocalStack では空だった。本番では直近のログ（最大4KB）が base64 で入る

## 参考ドキュメント

- [Node.js の Lambda ハンドラー](https://docs.aws.amazon.com/ja_jp/lambda/latest/dg/nodejs-handler.html)
- [Lambda 実行環境のライフサイクル](https://docs.aws.amazon.com/ja_jp/lambda/latest/dg/lambda-runtime-environment.html)
- [Lambda ランタイム（非推奨化のスケジュール）](https://docs.aws.amazon.com/ja_jp/lambda/latest/dg/lambda-runtimes.html)
- [AWS CLI v2 の変更点（バイナリパラメータ）](https://docs.aws.amazon.com/ja_jp/cli/latest/userguide/cliv2-migration-changes.html#cliv2-migration-binaryparam)
- [AWS CLI の設定（cli_binary_format）](https://docs.aws.amazon.com/ja_jp/cli/latest/userguide/cli-configure-files.html#cli-config-cli_binary_format)
- [LocalStack: Lambda](https://docs.localstack.cloud/user-guide/aws/lambda/)

---

# 演習6: CloudWatch Logs — ログを追う

## 自分のまとめ

- CloudWatch Logs は、AWS サービスやアプリなどから出力されたログの収集・監視・保存などができるサービス
- ロググループとは、アプリやサービス単位のログストリームの集まりのこと。今回であれば Lambda の関数一つがグループの単位になる
- ログストリームは、アプリや関数の実行環境（1コンテナにつき1つ）ごとにまとまって出力されたもの
- RequestId は、関数や処理の呼び出しごとに生成される

## ログの単位

| 単位 | 何ごとに1つか | 今回の例 |
| --- | --- | --- |
| ロググループ | 関数1つ（名前は `/aws/lambda/<関数名>` で自動的に決まる） | `/aws/lambda/log-event` |
| ログストリーム | 実行環境（コンテナ）1つ | `2026/11/26/[$LATEST]c9240a9f...` |
| RequestId | invoke 1回（START〜REPORT の一区切り） | `ec8621af-...` |

- 同じ実行環境が使い回されている間は、同じストリームに書き続ける（1つのストリームに RequestId のちがう invoke が3回ぶん入っていた）
- `update-function-code` のあとや、しばらく呼ばれずにコンテナが片付けられたあとは、新しい実行環境が立ち上がるので、新しいストリームになる
- 1つの実行環境は、一度に1つのリクエストしか処理しない。同時に2回 invoke すると実行環境が2つになり、ストリームも2つになる（同時実行）

## 実行したコマンド

```zsh
# ロググループを探す
aws logs describe-log-groups

# 直近のログを表示する（10m では何も出なかったので 1d に広げた）
aws logs tail /aws/lambda/log-event --since 1d

# 流しっぱなしにして、別のターミナルで invoke する
aws logs tail /aws/lambda/log-event --follow
```

## つまずいたところ

1. **ログストリームを「イベントごと」「関数単位」と考えた**
   正しくは実行環境ごと。1つのストリームに複数の RequestId が入っていること、update-function でストリームが変わったことから確かめられる
2. **同時に2回 invoke してもストリームは1つだと考えた**
   実行環境は一度に1つのリクエストしか処理しないので、2つ目の実行環境ができ、ストリームも2つになる
3. **`--since 10m` で何も出なかった**
   最後に invoke してから10分以上たっていたため。`--since` は「どこまでさかのぼるか」

## LocalStack と本番 AWS の違いメモ

- 本番では、Lambda の実行ロールに `logs:CreateLogGroup` / `logs:CreateLogStream` / `logs:PutLogEvents` の権限がないとログが出ない（`AWSLambdaBasicExecutionRole` で付けるのが定番）。LocalStack はそこを厳しくチェックしない
- LocalStack は、本番とまったく同じ数だけ実行環境を立てるとは限らない
- `} "key": "value"` のように行が崩れて見えるのは表示の問題。Node.js ランタイムは複数行のログを1イベントにまとめるため改行を `\r` に置き換えていて、ターミナルが行頭から書き重ねている（本番も同じ）

## 参考ドキュメント

- [CloudWatch Logs の概念（ロググループとログストリーム）](https://docs.aws.amazon.com/ja_jp/AmazonCloudWatch/latest/logs/CloudWatchLogsConcepts.html)
- [Lambda の実行環境のライフサイクル](https://docs.aws.amazon.com/ja_jp/lambda/latest/dg/lambda-runtime-environment.html)
- [Lambda の同時実行について](https://docs.aws.amazon.com/ja_jp/lambda/latest/dg/lambda-concurrency.html)
- [aws logs tail（CLI リファレンス）](https://awscli.amazonaws.com/v2/documentation/api/latest/reference/logs/tail.html)

---

# 演習7: SQS と SNS — メッセージを渡す

## 自分のまとめ

- SQSでメッセージを送って、受け取っても即座には消えない。理由としては相手が受け取って処理が完了したという確証がこのSQSのアーキテクチャなので、仮に失敗したとしても再処理できるようになっている。
- Visibility timeoutを設定すると、1回receiveをするとその間はrecieveしたとしても他の人からメッセージを受け取れない。これが適切に設定されていないと二重処理される可能性がある。
- SNSはサブスクライブしている相手に対して一斉に送信するのに対して、SQSはpull型の仕組みなので受け取った側が1件のメッセージを処理するといった形にある

## メッセージの状態

| 状態 | きっかけ | `get-queue-attributes` で見える数 |
| --- | --- | --- |
| 受け取れる | send した直後 / VisibilityTimeout が切れた | `ApproximateNumberOfMessages` |
| 他の人から見えない | 誰かが receive した（VisibilityTimeout の間） | `ApproximateNumberOfMessagesNotVisible` |
| 消える | 受け取った人が `delete-message` した | どちらも 0 |

- 「処理が終わった」という確証は、受け手が `delete-message` を呼ぶことで SQS に伝わる（TCP の ACK に近いが、ACK は「届いた」、delete は「処理まで終わった」の確認）
- VisibilityTimeout は何もしなくても初期値 30 秒で効いている。処理にかかる最大時間より長くしておく。処理中に延長するには `change-message-visibility`
- 削除には MessageId ではなく `ReceiptHandle` を使う。ReceiptHandle は「受け取り1回」ごとに毎回変わる札で、受け取った人だけが消せる
- SNS → SQS は、SNS がメッセージを JSON で包んでキューに新しく送っている。そのため SQS 側の MessageId は publish のときとは別になり、元の本文は Body の `Message` に入る

## 受け取れる相手の数

| | 1件のメッセージを処理する相手 | 仕組み |
| --- | --- | --- |
| SQS だけ | 1人（受け手を増やすと手分けして片付ける） | 受け手が取りに来る（pull） |
| SNS | サブスクライブしている全員（ファンアウト） | SNS が配る（push） |

1つの出来事を複数のシステムにそれぞれ処理させたいときは、SNS トピックに複数の SQS キューをサブスクライブさせる。

## 実行したコマンド

```zsh
QUEUE_URL=http://sqs.ap-northeast-1.localhost.localstack.cloud:4566/000000000000/day01-queue

# キューを作って送る・受け取る・消す
aws sqs create-queue --queue-name day01-queue
aws sqs send-message --queue-url "$QUEUE_URL" --message-body "test message"
aws sqs receive-message --queue-url "$QUEUE_URL"
aws sqs delete-message --queue-url "$QUEUE_URL" --receipt-handle "<受け取ったときの ReceiptHandle>"

# キューの属性を見る（--attribute-names がないと何も返らない）
aws sqs get-queue-attributes --queue-url "$QUEUE_URL" --attribute-names All

# トピックを作り、キューをサブスクライブさせて publish する
aws sns create-topic --name day01-queue   # ※教材の名前は day01-topic
aws sns subscribe --topic-arn arn:aws:sns:ap-northeast-1:000000000000:day01-queue \
  --protocol sqs --notification-endpoint arn:aws:sqs:ap-northeast-1:000000000000:day01-queue
aws sns publish --topic-arn arn:aws:sns:ap-northeast-1:000000000000:day01-queue --message "Hello World"
aws sqs receive-message --queue-url "$QUEUE_URL"
```

## つまずいたところ

1. **delete-message を「いらないものを例外的に消すコマンド」だと考えた**
   実際は、処理が終わるたびに毎回呼ぶ最後の一手。SQS は受け取られただけでは決して消さない
2. **`get-queue-attributes` が何も返さなかった**
   `--attribute-names` で欲しい属性を指定する必要がある（全部なら `All`）
3. **待ち時間の属性を `ReceiveMessageWaitTimeSeconds` だと考えた**
   これはキューが空のときに receive が待つ秒数（ロングポーリング）。受け取ったあとのメッセージが隠れる時間は `VisibilityTimeout`
4. **VisibilityTimeout 切れで起きることを「二重送信」と呼んだ**
   送った側は何もしていない。キューが同じメッセージをもう一度渡すので「二重処理」
5. **subscribe の `--notification-endpoint` にキューの URL を渡した**
   `InvalidParameter: SQS endpoint ARN` と出た。SQS の場合はキューの ARN を渡す
6. **トピック名をキューと同じ `day01-queue` にした**
   別サービスなので作れてしまうが、ARN のサービス部分しか違わず紛らわしい
7. **SQS は「一部に送る」と考えた**
   SQS は自分から送らない。受け手が取りに来て、1件を処理するのは1人

## LocalStack と本番 AWS の違いメモ

- 本番では、SQS キューに「この SNS トピックから送ってよい」というキューポリシー（`sqs:SendMessage`、`aws:SourceArn` 条件）がないと SNS から届かない。LocalStack ではなくても届いた
- 標準キューは、本番では VisibilityTimeout を正しく設定していても、まれに同じメッセージが2回届く（少なくとも1回の配信）。受け手は2回来ても困らない作りにする
- キュー URL は LocalStack では `sqs.<region>.localhost.localstack.cloud:4566` の形。本番は `https://sqs.<region>.amazonaws.com/<アカウントID>/<キュー名>`

## 参考ドキュメント

- [Amazon SQS の基本的なアーキテクチャ](https://docs.aws.amazon.com/ja_jp/AWSSimpleQueueService/latest/SQSDeveloperGuide/sqs-basic-architecture.html)
- [SQS の可視性タイムアウト](https://docs.aws.amazon.com/ja_jp/AWSSimpleQueueService/latest/SQSDeveloperGuide/sqs-visibility-timeout.html)
- [Lambda と SQS（可視性タイムアウトの推奨値）](https://docs.aws.amazon.com/ja_jp/lambda/latest/dg/services-sqs-configure.html)
- [Amazon SQS キューへの Amazon SNS メッセージのファンアウト](https://docs.aws.amazon.com/ja_jp/sns/latest/dg/sns-sqs-as-subscriber.html)

---

# 仕上げ課題: S3 に置くと Lambda が動く

`s3-demo-bucket` の `uploads/` にオブジェクトを置くと、Lambda `day01-on-upload` がバケット名とキーをログに出す。`notes/` に置いたときは動かない。

## 自分のまとめ

- サービス間の連携を行う場合には機能にあったポリシーを設定する必要がある。今回の例であればs3にファイルがアップロードされた際に、lambda関数を呼び、cloudwatch logにログを吐くことから、s3が特定のリソースから呼ばれた時にのみlambdaをinvokeすることを許可するといった設定。
- ただしむやみやたらにつけるのではなく最小権限で作成する。
- 実行ロールとリソースポリシーかな。判断の軸は矢印が呼び出すのであればリソースポリシー、読みに行くのであれば実行ロール

## 全体の流れ

```
自分 →(put-object / cp)→ S3 →(event を渡して直接呼ぶ)→ Lambda →(console.log)→ CloudWatch Logs
```

- CloudWatch Logs は途中でイベントを受け渡す役ではなく、Lambda が書いた結果の置き場（流れの一番最後）
- event を作るのは S3。演習5の `--payload` と違い、JSON の形は S3 が決める
- S3 は「1オブジェクトにつき1回」関数を呼ぶ。4ファイルを `cp --recursive` で上げると 4回、別々の RequestId で呼ばれ、各 event の `Records` には1件ずつ入る

## 2つの設定と2つの権限

| | 決めること | 付ける場所 | 今回の中身 |
| --- | --- | --- | --- |
| 通知設定 | いつ・どの関数を呼ぶか | バケット（`put-bucket-notification-configuration`） | `s3:ObjectCreated:*`、関数の ARN、prefix `uploads/` |
| リソースポリシー | 誰がこの関数を呼んでよいか（関数に**入ってくる**呼び出し） | Lambda 関数（`add-permission`） | `s3.amazonaws.com` が、`s3-demo-bucket` からに限り `lambda:InvokeFunction` |
| 実行ロール | 関数が処理中に他のサービスへ何をしてよいか（関数から**出ていく**操作） | 関数に設定したロール（演習2の `sample-role`） | `s3-demo-bucket` の ListBucket / GetObject |

- 関数を改造してアップロードされたファイルを `GetObject` で読むなら、確認するのは実行ロールの側
- 本物の AWS では、通知設定を保存するときに S3 が「この関数を呼べるか」を確かめるので、`add-permission` を先に実行する

## イベントタイプ

| イベント | いつ出るか |
| --- | --- |
| `s3:ObjectCreated:Put` | `put-object`、ローカルから `aws s3 cp` |
| `s3:ObjectCreated:Post` | ブラウザのフォームから POST でアップロード |
| `s3:ObjectCreated:Copy` | S3 の中で別のオブジェクトから複製（`cp s3://... s3://...`） |
| `s3:ObjectCreated:CompleteMultipartUpload` | 大きいファイルを分割して送ったとき（CLI の初期設定では 8MB 以上） |

どんな手段で作られても拾いたいので `s3:ObjectCreated:*` を使った。

## 実行したコマンド

```zsh
# 関数を作り、設定（handler）を直して確認する
aws lambda update-function-configuration --function-name day01-on-upload --handler day01/day01-on-upload.handler
aws lambda invoke --function-name day01-on-upload --log-type Tail --query "LogResult" --output text response.json | base64 --decode

# S3 からの呼び出しを許可する（最初は source-arn なし → 次に my-bucket のまま → s3-demo-bucket で作り直し）
aws lambda remove-permission --function-name day01-on-upload --statement-id s3
aws lambda add-permission --function-name day01-on-upload --statement-id s3 \
  --action lambda:InvokeFunction --principal s3.amazonaws.com \
  --source-arn arn:aws:s3:::s3-demo-bucket

# 通知設定（最初は Filter なし → notes/ でも呼ばれることを確認してから prefix を追加）
aws s3api put-bucket-notification-configuration --bucket s3-demo-bucket --notification-configuration file://config/notification.json
aws s3api get-bucket-notification-configuration --bucket s3-demo-bucket

# 置いてログを見る
aws s3 cp notes/ s3://s3-demo-bucket/notes --recursive     # 呼ばれない
aws s3 cp notes/ s3://s3-demo-bucket/uploads --recursive   # 4回呼ばれる
aws logs tail /aws/lambda/day01-on-upload --since 1m
```

## つまずいたところ

1. **流れを「S3 → CloudWatch Logs → Lambda」だと考えた**
   S3 が Lambda を直接呼ぶ。Logs は Lambda の出力先
2. **呼び出しの条件を「ポリシーで設定する」と考えた**
   ポリシーは許可だけ。「いつ誰を呼ぶか」はバケットの通知設定
3. **ローカルからの `aws s3 cp` を `Copy` イベントだと考えた**
   中身を新しく送るので `Put`（大きいと `CompleteMultipartUpload`）。`Copy` は S3 同士の複製
4. **リソースポリシーの向きを「lambda が s3 の関数を呼んで良い」と言った**
   正しくは「S3 が Lambda の関数を呼んで良い」。呼ぶのが S3、呼ばれるのが Lambda
5. **`--source-arn` にドキュメント例の `my-bucket` を入れたままにした**
   出力の `Condition` を見て気づき、`s3-demo-bucket` で作り直した
6. **Filter なしでも「何も起きない」と見えた**
   `logs tail` で演習5の `/aws/lambda/log-event` を見ていた。関数ごとにロググループは別
7. **`JSON.stringify(event, null, 2)` のログが崩れて読めなかった**
   改行がターミナル上で行頭に戻って上書きされていた。整形せず1行で出すと読める
8. **`?? ""` で取り出し失敗を防げると思った**
   `??` が見るのは最後の値だけ。途中の `Records` や `s3` が無いと、その前に TypeError で止まる
9. **`GetObject` を足すのは「リソースポリシー」と答えた**
   関数から S3 へ読みに行く操作なので実行ロール

## LocalStack と本番 AWS の違いメモ

- 条件等が厳格ではないので、ないリソース等を指定しても通ってしまう
- 本番では、通知設定を保存するときに S3 が関数を呼べるかを確かめる。`add-permission` が無いと `Unable to validate the following destination configurations` で保存できない。LocalStack は確かめないので順番が逆でも通る
- 本番では `--source-arn` に加えて `--source-account` も付けるのが推奨（S3 の ARN にはアカウント ID が入らないため、他人のアカウントの同名バケットと区別できない）
- S3 イベントのキーは URL エンコードされて届く。LocalStack ではスペースが `%20`、本番では `+` になる。そのまま `get-object` に使うと `NoSuchKey` になるので、デコードしてから使う
- `--log-type Tail` で結果のログを受け取れるのは自分で invoke したときだけ。S3 から呼ばれた分は CloudWatch Logs で確認する（本番も同じ）

## 参考ドキュメント

- [Amazon S3 イベント通知](https://docs.aws.amazon.com/ja_jp/AmazonS3/latest/userguide/EventNotifications.html)
- [S3 イベント通知のタイプ](https://docs.aws.amazon.com/ja_jp/AmazonS3/latest/userguide/notification-how-to-event-types-and-destinations.html)
- [Lambda で Amazon S3 イベント通知を処理する](https://docs.aws.amazon.com/ja_jp/lambda/latest/dg/with-s3.html)
- [Lambda のリソースベースのポリシー](https://docs.aws.amazon.com/ja_jp/lambda/latest/dg/access-control-resource-based.html)
- [Lambda 実行ロール](https://docs.aws.amazon.com/ja_jp/lambda/latest/dg/lambda-intro-execution-role.html)
- [put-bucket-notification-configuration（CLI リファレンス）](https://awscli.amazonaws.com/v2/documentation/api/latest/reference/s3api/put-bucket-notification-configuration.html)

---

# 片付けと Day1 の振り返り

## Day1 のまとめ（自分の言葉で3行）

- Day1では基本的なサービスをCLIを使って学んだ。
- 各々のサービスは最小限の権限で設定することが大切である。
- localstackでは本番のawsのcliではエラーになるようなことも通ってしまうので、気をつけて作成する必要がある

## 振り返りの3つの問い

1. **LocalStack と本物の AWS で、CLI の使い方が違うのはどこだけか**
   全てのサービスを `localhost:4566` で受け取る。認証情報はダミーで、アカウント `000000000000` のルートユーザーとして送っている。コマンドの書き方（`aws s3api ...` の部分）は本番と同じ
2. **信頼ポリシー・権限ポリシー・リソースポリシーの違い**
   権限ポリシーは何をどのリソースに対して良いかを決めるもの。信頼ポリシーは誰がこのロールを引き受けて良いかを決めるもの。リソースポリシーは誰がどの処理を呼び出せるか決めるもの（リソース側に付く）
3. **SQS と SNS の使い分け**
   一斉配信をするのなら SNS。重い処理などの非同期処理で、受け手が自分のペースで1件ずつ取りに来て処理するなら SQS

## 片付けで実行したコマンド

```zsh
# Lambda 関数
aws lambda delete-function --function-name log-event
aws lambda delete-function --function-name day01-on-upload
aws lambda list-functions

# S3（中身があると BucketNotEmpty になるので、先に中身を消す）
aws s3 rm s3://s3-demo-bucket --recursive
aws s3api delete-bucket --bucket s3-demo-bucket
aws s3api list-buckets

# DynamoDB（コンテナ作り直しで既に消えていた → ResourceNotFoundException）
aws dynamodb delete-table --table-name Day01Notes
aws dynamodb list-tables

# SQS と SNS
aws sqs delete-queue --queue-url "http://sqs.ap-northeast-1.localhost.localstack.cloud:4566/000000000000/day01-queue"
aws sns delete-topic --topic-arn arn:aws:sns:ap-northeast-1:000000000000:day01-queue

# IAM ロール（使っている Lambda を消してから最後に）
aws iam delete-role --role-name sample-role
aws iam list-roles
```

## つまずいたところ

1. **ロールを Lambda が使っていると `DeleteConflict` で消せないと考えた**
   `DeleteConflict` はロールにポリシーが付いたままのときのエラー。Lambda が使っていてもロールは消せてしまい、動かない関数が残る。だから消す順番は自分で考える
2. **信頼ポリシーを「AWS サービスに処理を任せるもの」、権限ポリシーを「誰にどの処理をさせるか」と説明した**
   信頼ポリシーは「誰がこのロールを引き受けてよいか」。権限ポリシーには「誰が」は書かず、付けた相手で決まる
3. **CLI の違いを「エンドポイントだけ」と答えた**
   認証情報（ダミーで受け付け、アカウント `000000000000` のルート扱い）も違う

## LocalStack と本番 AWS の違いメモ

- 作り直したロールの信頼ポリシーの `Action` が `stas:AssuemRole` とタイポしていたが、LocalStack では Lambda が動いた。本番ではロールを引き受けられず関数が動かない
- 本番ではロールにポリシーが付いたままだと `delete-role` が `DeleteConflict` になる。`list-role-policies` / `list-attached-role-policies` で確かめ、`delete-role-policy` / `detach-role-policy` で外してから消す
- バージョニングが有効なバケットは、本番では `s3 rm --recursive` のあとも古いバージョンと削除マーカーが残り、`delete-bucket` が `BucketNotEmpty` のままになる
- 本番では普段の操作にルートユーザーを使わない

## 参考ドキュメント

- [IAM ロールの削除](https://docs.aws.amazon.com/ja_jp/IAM/latest/UserGuide/id_roles_manage_delete.html)
- [S3 バケットの削除](https://docs.aws.amazon.com/ja_jp/AmazonS3/latest/userguide/delete-bucket.html)
- [アイデンティティベースおよびリソースベースのポリシー](https://docs.aws.amazon.com/ja_jp/IAM/latest/UserGuide/access_policies_identity-vs-resource.html)
