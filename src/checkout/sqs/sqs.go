package sqs

import (
	"context"
	"encoding/json"
	"fmt"
	"path"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/sqs"
	"github.com/aws/aws-sdk-go-v2/service/sqs/types"
	"go.opentelemetry.io/contrib/instrumentation/github.com/aws/aws-sdk-go-v2/otelaws"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/trace"
)

var tracer = otel.Tracer("github.com/open-telemetry/opentelemetry-demo/src/checkout/sqs")

var traceContext = propagation.TraceContext{}

// Payload represents the message body sent to SQS.
type Payload struct {
	CustomerID string `json:"customer_id"`
	OrderID    string `json:"order_id"`
}

// SQSQueue wraps an SQS client with a specific queue URL.
type SQSQueue struct {
	client   *sqs.Client
	QueueURL string
}

// NewSQSQueue initializes an SQS client (default config chain) and binds it with the provided queue URL.
func NewSQSQueue(ctx context.Context, queueURL string) (*SQSQueue, error) {
	cfg, err := config.LoadDefaultConfig(ctx)
	if err != nil {
		return nil, fmt.Errorf("load AWS config: %w", err)
	}
	otelaws.AppendMiddlewares(&cfg.APIOptions)

	return &SQSQueue{
		client:   sqs.NewFromConfig(cfg),
		QueueURL: queueURL,
	}, nil
}

// SendMessage sends the given Payload as JSON to the bound queue URL inside a PRODUCER span
// and propagates the trace context through the SQS message attributes.
// Returns the SQS MessageId on success.
func (q *SQSQueue) SendMessage(ctx context.Context, p Payload) (string, error) {
	b, err := json.Marshal(p)
	if err != nil {
		return "", fmt.Errorf("marshal payload: %w", err)
	}

	queueName := path.Base(q.QueueURL)
	ctx, span := tracer.Start(ctx, queueName+" publish",
		trace.WithSpanKind(trace.SpanKindProducer),
		trace.WithAttributes(
			attribute.String("messaging.system", "aws_sqs"),
			attribute.String("messaging.operation", "publish"),
			attribute.String("messaging.destination.name", queueName),
			attribute.String("messaging.destination.kind", "queue"),
		),
	)
	defer span.End()

	carrier := propagation.MapCarrier{}
	traceContext.Inject(ctx, carrier)
	attributes := make(map[string]types.MessageAttributeValue, len(carrier))
	for key, value := range carrier {
		attributes[key] = types.MessageAttributeValue{
			DataType:    aws.String("String"),
			StringValue: aws.String(value),
		}
	}

	out, err := q.client.SendMessage(ctx, &sqs.SendMessageInput{
		QueueUrl:          aws.String(q.QueueURL),
		MessageBody:       aws.String(string(b)),
		MessageAttributes: attributes,
	})
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return "", fmt.Errorf("send message: %w", err)
	}
	if out.MessageId == nil {
		err := fmt.Errorf("send message succeeded but MessageId was nil")
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return "", err
	}
	span.SetAttributes(attribute.String("messaging.message.id", *out.MessageId))
	return *out.MessageId, nil
}
