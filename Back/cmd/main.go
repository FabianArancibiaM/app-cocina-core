package main

import (
	"database/sql"
	"fmt"
	"log"
	"net"
	"net/http"

	"github.com/fabian/platillo/internal/config"
	"github.com/fabian/platillo/internal/handler"
	"github.com/fabian/platillo/internal/middleware"
	"github.com/fabian/platillo/internal/repository"
	"github.com/fabian/platillo/internal/service"
	"github.com/gin-gonic/gin"
	_ "github.com/lib/pq"
)

func main() {
	// 1. Configuración
	config.Load()

	// 2. Base de datos
	db, err := sql.Open("postgres", config.App.DBURL)
	if err != nil {
		log.Fatalf("error conectando a la base de datos: %v", err)
	}
	defer db.Close()
	if err := db.Ping(); err != nil {
		log.Fatalf("la base de datos no responde: %v", err)
	}
	log.Println("✓ Base de datos conectada")

	// 3. Repositorios
	usuarioRepo := repository.NewUsuarioRepo(db)
	platoRepo := repository.NewPlatoRepo(db)
	comentarioRepo := repository.NewComentarioRepo(db)
	ingredienteRepo := repository.NewIngredienteRepo(db)

	// 4. Servicios
	claudeSvc := service.NewClaudeService()
	authSvc := service.NewAuthService(usuarioRepo)
	usuarioSvc := service.NewUsuarioService(usuarioRepo)
	platoSvc := service.NewPlatoService(platoRepo, usuarioRepo, comentarioRepo, claudeSvc)

	// 5. Handlers
	authH := handler.NewAuthHandler(authSvc)
	usuarioH := handler.NewUsuarioHandler(usuarioSvc)
	platoH := handler.NewPlatoHandler(platoSvc)
	comentarioH := handler.NewComentarioHandler(comentarioRepo)
	ingredienteH := handler.NewIngredienteHandler(ingredienteRepo)

	// 6. Router
	if config.App.Env == "production" {
		gin.SetMode(gin.ReleaseMode)
	}
	r := gin.Default()
	r.Use(corsMiddleware())
	r.SetTrustedProxies(nil)

	// Health check
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	// Auth
	auth := r.Group("/auth")
	{
		auth.POST("/register", authH.Register)
		auth.POST("/login", authH.Login)
	}

	// Usuarios
	usuarios := r.Group("/usuarios")
	{
		usuarios.GET("/:id", usuarioH.GetPerfil)
		usuarios.PUT("/me", middleware.RequireAuth(), usuarioH.UpdatePerfil)
		usuarios.POST("/:id/seguir", middleware.RequireAuth(), usuarioH.ToggleSeguir)
	}

	// Platos
	platos := r.Group("/platos")
	{
		platos.GET("", platoH.Feed)
		platos.GET("/feed", middleware.RequireAuth(), platoH.FeedPersonalizado)
		platos.GET("/buscar", platoH.Buscar)
		platos.GET("/:id", platoH.GetByID)
		platos.POST("", middleware.RequireAuth(), platoH.Create)
		platos.PUT("/:id", middleware.RequireAuth(), platoH.Update)
		platos.DELETE("/:id", middleware.RequireAuth(), platoH.Delete)
		platos.POST("/:id/guardar", middleware.RequireAuth(), platoH.ToggleGuardado)
		platos.POST("/:id/puntuar", middleware.RequireAuth(), comentarioH.Puntuar)
		platos.GET("/:id/comentarios", comentarioH.List)
		platos.POST("/:id/comentarios", middleware.RequireAuth(), comentarioH.Create)
	}

	// Comentarios
	r.DELETE("/comentarios/:id", middleware.RequireAuth(), comentarioH.Delete)

	// Ingredientes y Tags
	r.GET("/ingredientes", ingredienteH.List)
	r.GET("/ingredientes/:id/platos", ingredienteH.PlatosByIngrediente)
	r.GET("/tags", ingredienteH.ListTags)

	addr := fmt.Sprintf("0.0.0.0:%s", config.App.Port)
	ln, err := net.Listen("tcp4", addr) // forzar IPv4
	if err != nil {
		log.Fatalf("error abriendo puerto: %v", err)
	}
	log.Printf("✓ Servidor iniciado en http://127.0.0.1:%s\n", config.App.Port)
	if err := r.RunListener(ln); err != nil {
		log.Fatalf("error iniciando servidor: %v", err)
	}
}

func corsMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET,POST,PUT,DELETE,OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Authorization,Content-Type")
		c.Header("X-Content-Type-Options", "nosniff")
		c.Header("X-Frame-Options", "DENY")
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	}
}
