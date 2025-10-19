package main

import (
	"net/http"
	"sync"
	"math/rand"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

type Player struct {
	ID    string  `json:"id"`
	Name  string  `json:"name"`
	X     int     `json:"x"`
	Y     int     `json:"y"`
	Color string  `json:"color"`
}

type GameState struct {
	Players map[string]*Player
	Mutex   sync.Mutex
}

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

var game = GameState{
	Players: make(map[string]*Player),
}

func randomID(n int) string {
	letters := []rune("abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789")
	b := make([]rune, n)
	for i := range b {
		b[i] = letters[rand.Intn(len(letters))]
	}
	return string(b)
}

func randomColor() string {
	colors := []string{
		"#e74c3c", "#3498db", "#2ecc71", "#f1c40f", "#9b59b6", "#1abc9c", // Яркие цвета
		"#ff7675", "#74b9ff", "#55efc4", "#ffeaa7", "#a29bfe", "#81ecec", // Пастельные
		"#d63031", "#0984e3", "#00b894", "#fdcb6e", "#6c5ce7", "#00cec9", // Насыщенные
	}
	return colors[rand.Intn(len(colors))]
}

func randomName() string {
	adjectives := []string{
		"Счастливый", "Быстрый", "Храбрый", "Умный", "Удачливый",
		"Волшебный", "Проворный", "Сообразительный", "Крутой", "Супер",
		"Мега", "Гипер", "Скоростной", "Про", "Эпичный",
	}
	nouns := []string{
		"Панда", "Тигр", "Орел", "Лиса", "Волк",
		"Дракон", "Рыцарь", "Ниндзя", "Бегун", "Герой",
		"Робот", "Пилот", "Гонщик", "Звезда", "Волшебник",
	}

	return adjectives[rand.Intn(len(adjectives))] + " " + nouns[rand.Intn(len(nouns))]
}

// @title           Simple Website API
// @version         1.0
// @description     This is a simple website API with Swagger documentation
// @host           localhost:8080
// @BasePath       /api/v1

type Profile struct {
	Name        string `json:"name"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Skills      []string `json:"skills"`
	Contact     Contact `json:"contact"`
}

type Contact struct {
	Email    string `json:"email"`
	Phone    string `json:"phone"`
	LinkedIn string `json:"linkedin"`
}

func main() {
	r := gin.Default()

	// CORS configuration
	config := cors.DefaultConfig()
	config.AllowOrigins = []string{"*"}
	config.AllowMethods = []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"}
	config.AllowHeaders = []string{"Origin", "Content-Type", "Accept"}
	r.Use(cors.New(config))

	// Serve static files
	r.Static("/static", "./static")
	r.LoadHTMLGlob("templates/*")

	// API routes
	api := r.Group("/api/v1")
	{
		api.GET("/profile", getProfile)
	}

	// Swagger documentation
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// Web routes
	r.GET("/", homePage)
	r.GET("/ws", wsHandler)

	r.Run(":8080")
}

// @Summary Get profile information
// @Description Get detailed profile information
// @Tags profile
// @Produce json
// @Success 200 {object} Profile
// @Router /api/v1/profile [get]
func getProfile(c *gin.Context) {
	profile := Profile{
		Name:        "Namalkin",
		Title:       "Кое что умеющий разработчик",
		Description: "Даниил, 24 года. Программист бакалавр.",
		Skills:      []string{"Go", "JavaScript", "Docker", "REST API", "HTML/CSS"},
		Contact: Contact{
			Email:    "nanomalkin@gmail.com",
			Phone:    "+79123456789",
			LinkedIn: "https://t.me/namalkin",
		},
	}
	c.JSON(http.StatusOK, profile)
}

func homePage(c *gin.Context) {
	c.HTML(http.StatusOK, "index.html", nil)
}

func wsHandler(c *gin.Context) {
	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		return
	}
	defer conn.Close()

	rand.Seed(time.Now().UnixNano())
	playerID := randomID(8)
	color := randomColor()
	player := &Player{
		ID: playerID,
		Name: randomName(),
		X: rand.Intn(400),
		Y: rand.Intn(400),
		Color: color,
	}

	game.Mutex.Lock()
	game.Players[playerID] = player
	game.Mutex.Unlock()

	conn.WriteJSON(map[string]interface{}{
		"type": "init",
		"id": playerID,
		"players": game.Players,
	})

	for {
		var msg map[string]interface{}
		if err := conn.ReadJSON(&msg); err != nil {
			break
		}
		if msg["type"] == "move" {
			dx := int(msg["dx"].(float64))
			dy := int(msg["dy"].(float64))
			game.Mutex.Lock()
			if p, ok := game.Players[playerID]; ok {
				p.X += dx
				p.Y += dy
				if p.X < 0 { p.X = 0 }
				if p.Y < 0 { p.Y = 0 }
				if p.X > 400 { p.X = 400 }
				if p.Y > 400 { p.Y = 400 }
			}
			game.Mutex.Unlock()
		}
		conn.WriteJSON(map[string]interface{}{
			"type": "update",
			"players": game.Players,
		})
	}
	game.Mutex.Lock()
	delete(game.Players, playerID)
	game.Mutex.Unlock()
}