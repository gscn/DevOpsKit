// @title        DevOps Kit API
// @version      v1
// @description  DevOps Kit - IT 开发/运维工具箱后端 API。提供 CIDR 聚合、ASN 反查、时间转换、编解码及网络工具支持。
// @host         localhost:8080
// @BasePath     /
// @schemes      http https
package main

import (
	"fmt"
	"log"
	"os"
	"time"

	"DevOpsKit/internal/config"
	"DevOpsKit/internal/handler"
	"DevOpsKit/internal/service"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
	fiberSwagger "github.com/swaggo/fiber-swagger"

	_ "DevOpsKit/docs"
)

func main() {
	cfgPath := os.Getenv("CONFIG_PATH")
	if cfgPath == "" {
		cfgPath = "configs/config.yaml"
	}
	cfg, err := config.Load(cfgPath)
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	svc := service.NewCIDRService(cfg.CIDR.MaxIPsPerRequest, cfg.CIDR.MaxExpandIPs)
	h := handler.NewCIDRHandler(svc)
	asnSvc := service.NewASNService(cfg.ASN.Enabled, cfg.ASN.MaxIPsPerRequest, cfg.ASN.APIURL, cfg.ASN.TimeoutSeconds, cfg.ASN.Fields)
	asnH := handler.NewASNHandler(asnSvc)
	toolsSvc := service.NewToolsService(cfg.ASN.TimeoutSeconds)
	toolsH := handler.NewToolsHandler(toolsSvc)

	readTo := time.Duration(cfg.Server.ReadTimeoutSeconds) * time.Second
	writeTo := time.Duration(cfg.Server.WriteTimeoutSeconds) * time.Second
	if readTo <= 0 {
		readTo = 3 * time.Second
	}
	if writeTo <= 0 {
		writeTo = 3 * time.Second
	}
	app := fiber.New(fiber.Config{
		ReadTimeout:  readTo,
		WriteTimeout: writeTo,
		BodyLimit:    4 * 1024 * 1024, // 4MB 请求体限制
		ServerHeader: "DevOpsKit",     // 服务器标识
	})
	app.Use(recover.New())
	app.Use(logger.New())
	app.Use(cors.New(cors.Config{
		AllowOrigins: "*",
		AllowMethods: "GET,POST,OPTIONS",
		AllowHeaders: "Origin,Content-Type,Accept",
	}))

	app.Get("/swagger/*", fiberSwagger.WrapHandler)
	app.Get("/health", func(c *fiber.Ctx) error { return c.SendString("OK") })

	// 静态前端（web 目录，可选：若不存在则跳过）
	app.Static("/", "./web", fiber.Static{Index: "index.html"})

	v1 := app.Group("/v1")
	v1.Post("/cidr/aggregate", h.Aggregate)
	v1.Post("/cidr/expand", h.Expand)
	v1.Post("/cidr/contains", h.Contains)
	v1.Post("/cidr/merge", h.Merge)
	v1.Post("/cidr/set", h.Set)
	v1.Post("/cidr/normalize", h.Normalize)
	v1.Post("/asn/lookup", asnH.Lookup)
	v1.Post("/asn/stats", asnH.Stats)
	v1.Post("/asn/aggregate", asnH.AggregateByASN)
	v1.Post("/asn/prefixes", asnH.Prefixes)
	v1.Post("/asn/filter", asnH.Filter)
	v1.Post("/tools/ip-info", toolsH.IpInfo)
	v1.Post("/tools/dns", toolsH.DNS)

	port := cfg.Server.Port
	if port <= 0 {
		port = 8080
	}
	addr := fmt.Sprintf(":%d", port)
	log.Printf("listen %s", addr)
	if err := app.Listen(addr); err != nil {
		log.Fatalf("listen: %v", err)
	}
}
