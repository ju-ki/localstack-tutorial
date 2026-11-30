export const handler = async(event, context) => {
    const key = event["Records"][0]["s3"]["object"]["key"] ?? ""
    const bucket = event["Records"][0]["s3"]["bucket"]["name"] ?? ""
    const response = {"key": key, "bucket": bucket}
    console.log(response)
    return response
}