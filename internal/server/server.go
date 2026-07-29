package server

import (
	"net/http"

	"github.com/fede-quinteros/learning-go-shop/internal/config"
	"github.com/fede-quinteros/learning-go-shop/internal/services"
	"github.com/gin-gonic/gin"
	"github.com/rs/zerolog"

	_ "github.com/fede-quinteros/learning-go-shop/docs"

	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

type Server struct {
	Config         *config.Config
	logger         *zerolog.Logger
	authService    services.AuthServiceInterface
	userService    services.UserServiceInterface
	productService services.ProductServiceInterface
	uploadService  services.UploadServiceInterface
	cartService    services.CartServiceInterface
	orderService   services.OrderServiceInterface
}

func New(cfg *config.Config,
	logger *zerolog.Logger,
	authService services.AuthServiceInterface,
	userService services.UserServiceInterface,
	productService services.ProductServiceInterface,
	uploadService services.UploadServiceInterface,
	cartService services.CartServiceInterface,
	orderService services.OrderServiceInterface) *Server {
	return &Server{
		Config:         cfg,
		logger:         logger,
		authService:    authService,
		userService:    userService,
		productService: productService,
		uploadService:  uploadService,
		cartService:    cartService,
		orderService:   orderService,
	}
}

func (s *Server) SetupRoutes() *gin.Engine {
	router := gin.New()

	// Add middlewares
	router.Use(gin.Logger())
	router.Use(gin.Recovery())
	router.Use(s.CORSMiddleware())

	// Add routes
	router.GET("/health", s.healthCheckHandler)

	// add swagger docs
	router.GET("/docs/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	router.StaticFile("/api-docs", "./docs/rapidoc.html")

	router.Static("/uploads", "./uploads")

	router.GET("/playground", s.playgroundHandler())
	router.GET("/playground/public", s.playgroundPublicHandler())
	router.GET("/playground/protected", s.playgroundProtectedHandler())

	graphqlPublic := router.Group("/graphql/public")
	graphqlPublic.Use(s.graphqlMiddleware())
	graphqlPublic.POST("/", s.graphqlHandler())

	graphqlProtected := router.Group("/graphql")
	graphqlProtected.Use(s.authMiddleware())
	graphqlProtected.Use(s.graphqlMiddleware())
	graphqlProtected.POST("/", s.graphqlHandler())

	api := router.Group("/api/v1")
	{
		// auth routes
		auth := api.Group("/auth")
		{ //nolint:gocritic	// Add authentication routes
			auth.POST("/register", s.register)
			auth.POST("/login", s.login)
			auth.POST("/refresh", s.refreshToken)
			auth.POST("/logout", s.logout)
		}

		// admin routes
		protected := api.Group("/")
		protected.Use(s.authMiddleware())
		{
			// user routes
			users := protected.Group("/users")
			{
				userRoutes := users
				userRoutes.GET("/profile", s.getUserProfile)
				userRoutes.PUT("/profile", s.updateUserProfile)
			}

			// category routes
			categories := protected.Group("/categories")
			{
				categoryRoutes := categories
				categoryRoutes.POST("/", s.adminMiddleware(), s.createCategory)
				categoryRoutes.PUT("/:id", s.adminMiddleware(), s.updateCategory)
				categoryRoutes.DELETE("/:id", s.adminMiddleware(), s.deleteCategory)
			}

			// product routes
			products := protected.Group("/products")
			{
				productRoutes := products
				productRoutes.POST("/", s.adminMiddleware(), s.createProduct)
				productRoutes.PUT("/:id", s.adminMiddleware(), s.updateProduct)
				productRoutes.DELETE("/:id", s.adminMiddleware(), s.deleteProduct)
				productRoutes.POST("/:id/images", s.adminMiddleware(), s.uploadProductImage)
			}

			// cart routes
			cart := protected.Group("/cart")
			{
				cartRoutes := cart
				cartRoutes.GET("/", s.getCart)
				cartRoutes.POST("/items", s.addToCart)
				cartRoutes.PUT("/items/:id", s.updateCartItem)
				cartRoutes.DELETE("/items/:id", s.removeCartItem)
			}

			// order routes
			orders := protected.Group("/orders")
			{
				orderRoutes := orders
				orderRoutes.POST("/", s.createOrder)
				orderRoutes.GET("/", s.getOrders)
				orderRoutes.GET("/:id", s.getOrder)
			}
		}

		// public routes
		api.GET("/categories", s.getCategories)
		api.GET("/search", s.searchProducts)
		api.GET("/products", s.getProducts)
		api.GET("/products/:id", s.getProduct)
	}

	return router
}

func (s *Server) healthCheckHandler(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, gin.H{"status": "OK"})
}

func (s *Server) CORSMiddleware() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		ctx.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		ctx.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
		ctx.Writer.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, DELETE")

		if ctx.Request.Method == "OPTIONS" {
			ctx.AbortWithStatus(204)
			return
		}

		ctx.Next()
	}
}
