package main

import (
	"log"
	"net/http"

	"io"

	"github.com/gofiber/fiber/v2"
	"github.com/opentracing/opentracing-go"
	"github.com/opentracing/opentracing-go/ext"
	"github.com/uber/jaeger-client-go/config"
)

func convertToHTTPHeader(fh *fiber.Request) http.Header {
	h := http.Header{}
	fh.Header.VisitAll(func(key, value []byte) {
		h.Add(string(key), string(value))
	})
	return h
}

func main() {
	tracer, closer, err := initJaeger("service-c")
	if err != nil {
		log.Fatalf("error in  init %v", err)
	}
	defer closer.Close()
	opentracing.SetGlobalTracer(tracer)

	app := fiber.New()

	app.Get("/c", func(c *fiber.Ctx) error {
		httpHeader := convertToHTTPHeader(c.Request())
		spanCtx, _ := tracer.Extract(opentracing.HTTPHeaders, opentracing.HTTPHeadersCarrier(httpHeader))
		span := tracer.StartSpan("C_handler", ext.RPCServerOption(spanCtx))
		defer span.Finish()

		return c.SendString("End of all services")
	})

	log.Fatal(app.Listen(":8082"))
}

func initJaeger(service string) (opentracing.Tracer, io.Closer, error) {
	cfg := config.Configuration{
		ServiceName: service,
		Sampler:     &config.SamplerConfig{Type: "const", Param: 1},
		Reporter:    &config.ReporterConfig{LogSpans: true, LocalAgentHostPort: "localhost:6831"},
	}
	return cfg.NewTracer()
}
