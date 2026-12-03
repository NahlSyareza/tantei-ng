package routes

import (
	"tantei-ng/controllers"

	"github.com/gin-gonic/gin"
)

func RequiresAuthRoutes(router *gin.RouterGroup) {
	router.GET("/test_jwt", controllers.TestCtrller)

	router.GET("/account/verify", controllers.VerifyAccount)

	router.GET("/studyset/owned", controllers.GetOwnedStudyset)
	router.GET("/studyset/:studyset", controllers.ReadStudyset)
	router.POST("/studyset", controllers.CreateStudyset)
	router.PUT("/studyset/:studyset", controllers.UpdateStudyset)
	router.DELETE("/studyset/:studyset", controllers.DeleteStudyset)

	router.POST("/tracker", controllers.CreateTracker)
	router.PUT("/tracker", controllers.UpdateTracker)
	router.PUT("/tracker/remove_item", controllers.RemoveItemTracker)
	router.PUT("/tracker/reset", controllers.ResetTracker)
	router.POST("/tracker/refresh", controllers.RefreshCheckTracker)
	router.GET("/tracker", controllers.GetTracker)

}

func NgSetRoutes(router *gin.Engine) {
	router.POST("/account/register", controllers.RegisterAccount)
	router.POST("/account/login", controllers.LoginAccount)
	// router.POST("/account/owned/:oid", controllers.OwnedSetsByAccount)

	router.PUT("/gullywax", controllers.Gullywax)
	router.GET("/east_of_all/:studyset", controllers.EastOfAll)

	// router.GET("/radical_lists", controllers.GetRadicalLists)
	// router.POST("/radical_list", controllers.CreateRadicalList)
	// router.GET("/radical_list/:base_radical", controllers.GetRadicalList)
	// router.PUT("/radical_list/add/:radical_list", controllers.AddItemsRadicalList)
}
