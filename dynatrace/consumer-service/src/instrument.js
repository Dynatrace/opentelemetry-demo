const { NodeSDK } = require("@opentelemetry/sdk-node")
const { OTLPTraceExporter } = require("@opentelemetry/exporter-trace-otlp-grpc")
const { AwsInstrumentation } = require("@opentelemetry/instrumentation-aws-sdk")

const sdk = new NodeSDK({
    serviceName: process.env.OTEL_SERVICE_NAME ?? "consumer-service",
    traceExporter: new OTLPTraceExporter(),
    instrumentations: [
        new AwsInstrumentation({
            sqsExtractContextPropagationFromPayload: true,
        }),
    ],
})

sdk.start()

process.on("SIGTERM", () => {
    sdk.shutdown().finally(() => process.exit(0))
})
