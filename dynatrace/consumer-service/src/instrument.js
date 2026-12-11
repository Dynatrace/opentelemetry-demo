// Experiment (DREL-8670): only the AWS SDK instrumentation, no NodeSDK / exporter.
// Spans are captured by OneAgent through @opentelemetry/api (see index.js).
const { AwsInstrumentation } = require("@opentelemetry/instrumentation-aws-sdk")

new AwsInstrumentation()
