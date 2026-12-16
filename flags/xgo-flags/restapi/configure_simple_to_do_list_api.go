// This file is safe to edit. Once it exists it will not be overwritten

package restapi

import (
	"crypto/tls"
	"net/http"

	"github.com/go-openapi/errors"
	"github.com/go-openapi/runtime"
	"github.com/go-openapi/runtime/middleware"

	"github.com/go-swagger/examples/flags/xgo-flags/restapi/operations"
	"github.com/go-swagger/examples/flags/xgo-flags/restapi/operations/todos"
)

//go:generate swagger generate server --target ../../xgo-flags --name SimpleToDoListAPI --spec ../../swagger.yml --principal any --exclude-spec

func configureFlags(api *operations.SimpleToDoListAPIAPI) {
	// api.CommandLineOptionsGroups = []cmdutils.CommandLineOptionsGroup{ ... }
	_ = api
}

func configureAPI(api *operations.SimpleToDoListAPIAPI) http.Handler {
	// configure the api here
	api.ServeError = errors.ServeError

	// Set your custom logger if needed. Default one is log.Printf
	// Expected interface func(string, ...any)
	//
	// Example:
	// api.Logger = log.Printf

	api.UseSwaggerUI()
	// To continue using redoc as your UI, uncomment the following line
	// api.UseRedoc()

	// The spec is served at /swagger.json and the UI at {basePath}/docs.
	// To serve the spec at another path (e.g. under the base path), uncomment the following lines.
	// api.Middleware replaces the handler built by api.Serve: UseSwaggerUI and UseRedoc no longer
	// apply, so pick the UI here. Use api.Context().APIHandler for ReDoc.
	//
	// api.Middleware = func(builder middleware.Builder) http.Handler {
	//   return api.Context().APIHandlerSwaggerUI(builder, middleware.WithUISpecURL("/v1/swagger.json"))
	// }

	api.JSONConsumer = runtime.JSONConsumer()

	api.JSONProducer = runtime.JSONProducer()

	// Applies when the "x-todolist-token" header is set
	api.KeyAuth = func(token string) (any, error) {
		_ = token

		return nil, errors.NotImplemented("api key auth (key) x-todolist-token from header param [x-todolist-token] has not yet been implemented")
	}

	// To use the request context, or to add values to it, set KeyAuthCtx instead:
	// it takes precedence over KeyAuth. Always return a context, also with an error.
	//
	// api.KeyAuthCtx = func(ctx context.Context, token string) (context.Context, any, error) {
	//   return ctx, nil, errors.NotImplemented("api key auth (key) has not yet been implemented")
	// }

	// Set your custom authorizer if needed. Default one is security.Authorized()
	// Expected interface runtime.Authorizer
	//
	// Example:
	// api.APIAuthorizer = security.Authorized()
	// You may change here the memory limit for this multipart form parser. Below is the default (32 MB).
	// todos.FindMaxParseMemory = 32 << 20

	api.TodosAddOneHandler = todos.AddOneHandlerFunc(func(params todos.AddOneParams, principal any) middleware.Responder {
		_ = params
		_ = principal

		return middleware.NotImplemented("operation todos.AddOne has not yet been implemented")
	})
	api.TodosDestroyOneHandler = todos.DestroyOneHandlerFunc(func(params todos.DestroyOneParams, principal any) middleware.Responder {
		_ = params
		_ = principal

		return middleware.NotImplemented("operation todos.DestroyOne has not yet been implemented")
	})
	api.TodosFindHandler = todos.FindHandlerFunc(func(params todos.FindParams, principal any) middleware.Responder {
		_ = params
		_ = principal

		return middleware.NotImplemented("operation todos.Find has not yet been implemented")
	})
	api.TodosUpdateOneHandler = todos.UpdateOneHandlerFunc(func(params todos.UpdateOneParams, principal any) middleware.Responder {
		_ = params
		_ = principal

		return middleware.NotImplemented("operation todos.UpdateOne has not yet been implemented")
	})

	api.PreServerShutdown = func() {}

	api.ServerShutdown = func() {}

	return setupGlobalMiddleware(api.Serve(setupMiddlewares))
}

// The TLS configuration before HTTPS server starts.
func configureTLS(tlsConfig *tls.Config) {
	// Make all necessary changes to the TLS configuration here.
	_ = tlsConfig
}

// As soon as server is initialized but not run yet, this function will be called.
// If you need to modify a config, store server instance to stop it individually later, this is the place.
// This function can be called multiple times, depending on the number of serving schemes.
// scheme value will be set accordingly: "http", "https" or "unix".
func configureServer(server *http.Server, scheme, addr string) {
	_ = server
	_ = scheme
	_ = addr
}

// The middleware configuration is for the handler executors. These do not apply to the swagger.json document.
// The middleware executes after routing but before authentication, binding and validation.
func setupMiddlewares(handler http.Handler) http.Handler {
	return handler
}

// The middleware configuration happens before anything, this middleware also applies to serving the swagger.json document.
// So this is a good place to plug in a panic handling middleware, logging and metrics.
func setupGlobalMiddleware(handler http.Handler) http.Handler {
	// The server serves the spec it routes on (embedded from swagger.json) at /swagger.json.
	// To serve another document there, e.g. a spec written for your users, uncomment the following line.
	// docui is "github.com/go-openapi/runtime/server-middleware/docui"; mySpec is the JSON document, as []byte.
	//
	// handler = docui.ServeSpec(mySpec, handler)

	return handler
}
