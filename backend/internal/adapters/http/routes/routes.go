package routes

import (
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/websocket/v2"
	"github.com/morng-dev/erp/internal/adapters/http/handler"
	"github.com/morng-dev/erp/internal/adapters/http/middleware"
	"github.com/morng-dev/erp/internal/adapters/http/ws"
)

type Routes struct {
	authMW             *middleware.AuthMiddleware
	ratelimitMW        *middleware.RatelimitMW
	authHandler        *handler.AuthHandler
	userHandler        *handler.UserHandler
	profesHandler      *handler.ProfessionHandler
	permissionsHandler *handler.PermissionHandler
	assetHandler       *handler.AssetHandler
	roleHandler        *handler.RoleHandler
	repairHandler      *handler.RepairHandler
	categoryHandler    *handler.CategoryHandler
	NotifiWsHandler    *ws.NotificationWsHandler
	RepairWsHandler    *ws.RepairWsHandler
}

func NewRoutes(
	authMW *middleware.AuthMiddleware,
	ratelimitMW *middleware.RatelimitMW,
	authHandler *handler.AuthHandler,
	userHandler *handler.UserHandler,
	profesHandler *handler.ProfessionHandler,
	permissionsHandler *handler.PermissionHandler,
	assetHandler *handler.AssetHandler,
	roleHandler *handler.RoleHandler,
	repairHandler *handler.RepairHandler,
	categoryHandler *handler.CategoryHandler,
	NotifiWsHandler *ws.NotificationWsHandler,
	RepairWsHandler *ws.RepairWsHandler,

) *Routes {
	return &Routes{
		authHandler:        authHandler,
		authMW:             authMW,
		profesHandler:      profesHandler,
		permissionsHandler: permissionsHandler,
		assetHandler:       assetHandler,
		ratelimitMW:        ratelimitMW,
		roleHandler:        roleHandler,
		repairHandler:      repairHandler,
		categoryHandler:    categoryHandler,
		NotifiWsHandler:    NotifiWsHandler,
		RepairWsHandler:    RepairWsHandler,
	}
}

const (
	PermissionCreateProfession = "profession:create"
	PermissionReadProfession   = "profession:read"
	PermissionUpdateProfession = "profession:update"
	PermissionDeleteProfession = "profession:delete"
)

const (
	PermissionCreateAsset = "Asset:create"
	PermissionReadAsset   = "Asset:read"
	PermissionUpdateAsset = "Asset:update"
	PermissionDeleteAsset = "Asset:delete"
)

const (
	Ratelimitlogin          = "login"
	RatelimitRegister       = "register"
	Ratelimitforgetpassword = "forgetpassword"
	Ratelimitresetpassword  = "resetpassword"
	Ratelimitchangepassword = "changepassword"
)
const (
	RoleAdmin = "admin"
	RoleUser  = "user"
)

func (r *Routes) SetUpRoute(app *fiber.App) {

	api := app.Group("/api/v1")
	//auth
	auth := api.Group("/auth")
	auth.Post("/register", r.ratelimitMW.RatelimitRequest(5, RatelimitRegister, time.Minute), r.authHandler.Register)
	auth.Post("/login", r.ratelimitMW.RatelimitRequest(5, Ratelimitlogin, time.Minute), r.authHandler.Login)
	auth.Post("/forget-password", r.ratelimitMW.RatelimitRequest(10, Ratelimitforgetpassword, time.Hour), r.authHandler.ForgotPassword)
	auth.Post("/reset-password", r.authHandler.ResetPassword)
	auth.Post("/change-password", r.ratelimitMW.RatelimitRequest(5, Ratelimitchangepassword, 30*time.Minute), r.authMW.AuthRequire(), r.authHandler.Changepassword)
	//ws
	api.Get("/ws/notifications", r.authMW.AuthRequire(), middleware.WebSocketMiddleware(), websocket.New(r.NotifiWsHandler.Handle))
	api.Get("/ws/repair", r.authMW.AuthRequire(), middleware.WebSocketMiddleware(), websocket.New(r.RepairWsHandler.Handle))
	//user
	user := api.Group("/user")
	user.Get("/", r.authMW.Rolerequire(RoleAdmin), r.userHandler.GetUser)
	//profession
	profession := api.Group("/profession", r.authMW.AuthRequire())
	profession.Post("/", r.authMW.Rolerequire(RoleAdmin), r.authMW.PermissionRequire(PermissionCreateProfession), r.profesHandler.CreateProfession)
	profession.Get("/", r.profesHandler.GetProfessionAll)
	//role
	role := api.Group("/role", r.authMW.AuthRequire(), r.authMW.Rolerequire(RoleAdmin))
	role.Get("/", r.roleHandler.GetAllRole)
	role.Post("/", r.roleHandler.CreateRole)
	//permissions
	permission := api.Group("/permission", r.authMW.AuthRequire(), r.authMW.Rolerequire(RoleAdmin))
	permission.Get("/", r.authMW.PermissionRequire(PermissionReadProfession), r.permissionsHandler.GetAllPermissions)
	permission.Post("/", r.permissionsHandler.CreatePermission)
	permission.Put("/", r.permissionsHandler.UpdatePermission)
	//asset
	asset := api.Group("/asset", r.authMW.AuthRequire())
	asset.Get("/", r.assetHandler.GetAssetsAll, r.authMW.PermissionRequire(PermissionReadAsset))
	asset.Post("/", r.assetHandler.CreateAsset)
	asset.Get("/my", r.assetHandler.GetByOwner)
	//repair
	repair := api.Group("/repair", r.authMW.AuthRequire())
	repair.Get("/", r.authMW.Rolerequire(RoleAdmin), r.repairHandler.GetAllRepair)
	repair.Post("/", r.repairHandler.CreateRepair)
	//category
	category := api.Group("/category")
	category.Get("/", r.categoryHandler.GetAllCategory)
	category.Post("/", r.categoryHandler.CreateCategory)

}
