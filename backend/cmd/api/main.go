package main

import (
	"errors"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/morng-dev/erp/internal/adapters/http/handler"
	"github.com/morng-dev/erp/internal/adapters/http/middleware"
	"github.com/morng-dev/erp/internal/adapters/http/routes"
	"github.com/morng-dev/erp/internal/adapters/http/ws"

	"github.com/morng-dev/erp/internal/adapters/kafka/consumer"
	"github.com/morng-dev/erp/internal/adapters/kafka/producer"
	mail "github.com/morng-dev/erp/internal/adapters/mailer"
	"github.com/morng-dev/erp/internal/adapters/persistence/redis"
	"github.com/morng-dev/erp/internal/adapters/persistence/repositories"
	"github.com/morng-dev/erp/internal/adapters/realtime"
	"github.com/morng-dev/erp/internal/config"
	"github.com/morng-dev/erp/internal/core/kafkaservice"
	"github.com/morng-dev/erp/internal/core/services"
	"github.com/morng-dev/erp/internal/core/websocketservice"
)

func main() {
	cfg := config.LoadCongig()
	//db
	db := config.Setupdatabase(cfg)
	//redis cache
	clientRedis := config.SetupRedis(cfg)
	//SmtpMail
	mailer := mail.NewSmtpMailer(cfg.SMTP_HOST, cfg.SMTP_USERNAME, cfg.SMTP_PASSWORD, cfg.SMTP_FROM, cfg.APPURL, cfg.SMTP_PORT)
	//ws
	notifHub := realtime.NewNotificationHub(cfg.NodeID)
	repairHub := realtime.NewRepairHub(cfg.NodeID)

	notifWsService := websocketservice.NewNotificationWsService(notifHub)
	RepairWsService := websocketservice.NewRepairWsService(repairHub)
	//ws handler
	notiWebsocket := ws.NewWebSocketHandler(notifHub)
	repairWebsocket := ws.NewRepairWsHandler(repairHub)
	notifWSConsumer := consumer.NewNotificationWsConsumer(
		cfg.KafkaBrokers,
		cfg.NodeID,
		notifWsService,
	)
	repairWsConsumer := consumer.NewRepairWsConsumer(
		cfg.KafkaBrokers,
		cfg.NodeID,
		RepairWsService,
	)
	//redis cache
	userRedisRepo := redis.NewUserRedisRepo(clientRedis)
	PermissionRedisRepo := redis.NewPermissioncache(clientRedis)
	AssetRedisRepo := redis.NewAseetCache(clientRedis)
	//repo
	userRepo := repositories.NewUserRepository(db)
	roleRepo := repositories.NewRoleRepository(db)
	profesRepo := repositories.NewProfessionRepository(db)
	permissionRepo := repositories.NewPermissionsRepository(db)
	assetRepo := repositories.NewAssetsRepositories(db)
	locationsRepo := repositories.NewLocationsRepository(db)
	notifRepo := repositories.NewNotificationsRepository(db)
	repairRepo := repositories.NewRepairRepository(db)
	repairLogRepo := repositories.NewRepairLogRepository(db)
	categoryRepo := repositories.NewCategoryRepository(db)
	//kafkaRepo
	notifkafkaService := kafkaservice.NewNotificationHandler(notifRepo)

	//kafka producer
	notifiProducer := producer.NewNotificationProducer(cfg.KafkaBrokers...)
	repairProducer := producer.NewRepairProducer(cfg.KafkaBrokers...)
	//kafka consumer
	notifiConsumer := consumer.NewNotificationConsumer(cfg.KafkaBrokers, notifkafkaService)
	//service
	authrService := services.NewAuthService(userRepo, roleRepo, userRedisRepo, mailer)
	userService := services.NewUserService(userRepo, userRedisRepo)
	profesService := services.NewProfessionsService(profesRepo)
	permissionService := services.NewPermissionsService(permissionRepo, PermissionRedisRepo)
	assetService := services.NewAssetsService(assetRepo, locationsRepo, AssetRedisRepo)
	roleService := services.NewRoleService(roleRepo, permissionRepo)
	repairService := services.NewRepairService(repairRepo, repairLogRepo, userRepo, assetRepo, notifiProducer, repairProducer)
	categoryService := services.NewCategoryService(categoryRepo, profesRepo)
	//middle ware
	authMW := middleware.NewAuthMiddleware(cfg.JWTSecret, clientRedis, permissionService)
	ratelimitMW := middleware.NewRatelimitMW(clientRedis)

	authHandler := handler.NewAuthHandler(authrService)
	userHandler := handler.NewUserHandler(userService)
	profesHandler := handler.NewProfessionsHandler(profesService)
	permissionHandler := handler.NewPermissionHandler(permissionService)
	assetHandler := handler.NewAssetsHandler(assetService)
	roleHandler := handler.NewRoleHandler(roleService)
	repairHandler := handler.NewRepairHandler(repairService)
	categoryHandler := handler.NewCategoryHandler(categoryService)
	go notifiConsumer.Listen()
	go notifWSConsumer.Listen()
	go repairWsConsumer.Listen()
	app := fiber.New(fiber.Config{
		ProxyHeader:             fiber.HeaderXForwardedFor,
		EnableTrustedProxyCheck: true,
		TrustedProxies:          []string{"10.0.0.0/8", "172.16.0.0/12"},
		ErrorHandler: func(c *fiber.Ctx, err error) error {
			code := fiber.StatusInternalServerError
			msg := "เกิดข้อผิดพลาดภายในระบบ"
			var fe *fiber.Error
			if errors.As(err, &fe) {
				code = fe.Code
				msg = fe.Message
			}
			if code == fiber.StatusInternalServerError {

				log.Printf("[ERROR] %s %s: %v", c.Method(), c.Path(), err)
			}
			return c.Status(code).JSON(fiber.Map{

				"error": msg,
			})
		},
	})
	app.Use(recover.New())
	app.Use(logger.New())
	app.Use(cors.New(cors.Config{
		AllowOrigins: "*",
		AllowMethods: "GET,POST,PUT,DELETE,OPTIONS",
		AllowHeaders: "Origin,Content-Type,Accept,Authorization",
	}))
	app.Get("/health", func(c *fiber.Ctx) error {
		return c.Status(fiber.StatusOK).JSON(fiber.Map{
			"message": "health ok",
		})
	})
	routes := routes.NewRoutes(
		authMW,
		ratelimitMW,
		authHandler,
		userHandler,
		profesHandler,
		permissionHandler,
		assetHandler,
		roleHandler,
		repairHandler,
		categoryHandler,
		notiWebsocket,
		repairWebsocket,
	)
	routes.SetUpRoute(app)

	sigchan := make(chan os.Signal, 1)
	signal.Notify(sigchan, syscall.SIGINT, syscall.SIGTERM)
	defer signal.Stop(sigchan)
	go func() {
		<-sigchan
		notifiConsumer.Close()
		notifWSConsumer.Close()
		repairWsConsumer.Close()
		log.Println("shutting down graacfully...")

		if err := app.ShutdownWithTimeout(15 * time.Second); err != nil {
			log.Printf("failed to shutdown server: %v", err)
		}
	}()
	log.Printf("Server starting on port %s", cfg.APPPORT)
	log.Fatal(app.Listen(":" + cfg.APPPORT))
}
