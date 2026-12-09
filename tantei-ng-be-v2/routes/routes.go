package routes

import (
	"net/http"
	"tantei-ng-be-v2/controllers"
	"tantei-ng-be-v2/middlewares"
)

func AuthenticatedRoutes(mux *http.ServeMux, path string, handler func(http.ResponseWriter, *http.Request)) {
	mux.Handle(path, middlewares.AuthenticationMiddleware(http.HandlerFunc(handler)))
}

func Routes(mux *http.ServeMux) {
	mux.HandleFunc("/test/{params}", controllers.TestParams)
	mux.HandleFunc("/test_headers", controllers.TestHeaders)
	mux.HandleFunc("/test_json_body", controllers.TestJSONBody)

	mux.HandleFunc("POST /login", controllers.Login)
	mux.HandleFunc("POST /register", controllers.Register)

	// AuthenticatedRoutes(mux, "/test_mid", controllers.TestMid)
	AuthenticatedRoutes(mux, "GET /verify", controllers.Verify)

	AuthenticatedRoutes(mux, "GET /studyset/owned", controllers.GetOwnedStudyset)
	AuthenticatedRoutes(mux, "GET /studyset/{studyset}", controllers.GetStudyset)
	AuthenticatedRoutes(mux, "POST /studyset", controllers.CreateStudyset)
	AuthenticatedRoutes(mux, "PUT /studyset", controllers.UpdateStudyset)
	AuthenticatedRoutes(mux, "DELETE /studyset/{studyset}", controllers.DeleteStudyset)
	
	AuthenticatedRoutes(mux, "POST /tracker", controllers.CreateTracker)
}
