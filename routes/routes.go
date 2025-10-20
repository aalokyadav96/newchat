package routes

import (
	"naevis/dels"
	"naevis/middleware"
	"naevis/newchat"
	"naevis/ratelim"
	"net/http"

	"github.com/julienschmidt/httprouter"
)

func AddStaticRoutes(router *httprouter.Router) {
	router.ServeFiles("/static/uploads/*filepath", http.Dir("static/uploads"))
}

func AddNewChatRoutes(router *httprouter.Router, hub *newchat.Hub, rateLimiter *ratelim.RateLimiter) {
	router.GET("/api/v1/newchats/all", middleware.Authenticate(newchat.GetUserChats))
	router.POST("/api/v1/newchats/init", middleware.Authenticate(newchat.InitChat))

	// This should likely be protected; token could be in query or header
	router.GET("/ws/newchat/:room", middleware.Authenticate(newchat.WebSocketHandler(hub)))

	router.POST("/newchat/upload", middleware.Authenticate(newchat.UploadHandler(hub)))
	router.POST("/newchat/edit", middleware.Authenticate(newchat.EditMessageHandler(hub)))
	router.POST("/newchat/delete", middleware.Authenticate(newchat.DeleteMessageHandler(hub)))

	// router.GET("/newchat/:room/poll", middleware.Authenticate(newchat.PollMessagesHandler))

	router.GET("/api/v1/newchat/:room", middleware.Authenticate(newchat.GetChat))
	router.POST("/api/v1/newchat/:room/message", middleware.Authenticate(newchat.CreateMessage))
	router.DELETE("/api/v1/newchat/:room/message/:msgid", middleware.Authenticate(dels.DeletesMessage))

	/**/

	router.PUT("/api/v1/newchat/:room/message/:msgid", middleware.Authenticate(newchat.UpdateMessage))

}
