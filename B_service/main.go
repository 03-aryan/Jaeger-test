package main

import (
	"log"
	"net/http"

	"github.com/gofiber/fiber/v2"
	"github.com/opentracing/opentracing-go"
	"github.com/opentracing/opentracing-go/ext"
	"github.com/uber/jaeger-client-go/config"
	"io"
)

func convertToHTTPHeader(fh *fiber.Request) http.Header {
	h := http.Header{}
	fh.Header.VisitAll(func(key, value []byte) {
		h.Add(string(key), string(value))
	})
	return h
}

func main() {
	tracer, closer, err := initJaeger("service-b")
	if err != nil {
		log.Fatalf("error in  init %v", err)
	}
	defer closer.Close()
	opentracing.SetGlobalTracer(tracer)

	app := fiber.New()

	app.Get("/b", func(c *fiber.Ctx) error {
		httpHeader := convertToHTTPHeader(c.Request())
		spanCtx, _ := tracer.Extract(opentracing.HTTPHeaders, opentracing.HTTPHeadersCarrier(httpHeader)) // using the span received from A
		span := tracer.StartSpan("B_handler", ext.RPCServerOption(spanCtx))
		defer span.Finish()

		// Inject span into request to service C
		req, _ := http.NewRequest("GET", "http://localhost:8082/c", nil)
		_ = tracer.Inject(span.Context(), opentracing.HTTPHeaders, opentracing.HTTPHeadersCarrier(req.Header))

		http.DefaultClient.Do(req)
		return c.SendString("b called c")
	})

	log.Fatal(app.Listen(":8081"))
}

func initJaeger(service string) (opentracing.Tracer, io.Closer, error) {
	cfg := config.Configuration{
		ServiceName: service,
		Sampler:     &config.SamplerConfig{Type: "const", Param: 1},
		Reporter:    &config.ReporterConfig{LogSpans: true, LocalAgentHostPort: "localhost:6831"},
	}
	return cfg.NewTracer()
}
