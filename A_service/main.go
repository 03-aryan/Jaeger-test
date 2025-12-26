package main

import (
	"log"
	"net/http"

	"io"

	"github.com/gofiber/fiber/v2"
	"github.com/opentracing/opentracing-go"
	"github.com/uber/jaeger-client-go/config"
)

// entry point to our servuce b and c

func main() {
	tracer, closer, err := initJaeger("service-a")
	if err != nil {
		log.Fatalf("error in init %v", err)
	}
	defer closer.Close()
	opentracing.SetGlobalTracer(tracer)

	app := fiber.New()

	app.Get("/a", func(c *fiber.Ctx) error {
		span := tracer.StartSpan("A_handler")
		defer span.Finish()

		// Inject span into request to service B
		req, _ := http.NewRequest("GET", "http://localhost:8081/b", nil)
		_ = tracer.Inject(span.Context(), opentracing.HTTPHeaders, opentracing.HTTPHeadersCarrier(req.Header))

		http.DefaultClient.Do(req)
		return c.SendString("a called b")
	})

	log.Fatal(app.Listen(":8080"))
}

func initJaeger(service string) (opentracing.Tracer, io.Closer, error) {
	cfg := config.Configuration{
		ServiceName: service,
		Sampler:     &config.SamplerConfig{Type: "const", Param: 1},
		Reporter:    &config.ReporterConfig{LogSpans: true, LocalAgentHostPort: "localhost:6831"},
	}
	return cfg.NewTracer()
}
