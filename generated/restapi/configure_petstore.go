// This file is safe to edit. Once it exists it will not be overwritten

package restapi

import (
	"crypto/tls"
	"net/http"

	"github.com/go-openapi/errors"
	"github.com/go-openapi/runtime"
	"github.com/go-openapi/runtime/middleware"

	"github.com/go-swagger/examples/generated/restapi/operations"
	"github.com/go-swagger/examples/generated/restapi/operations/pet"
	"github.com/go-swagger/examples/generated/restapi/operations/store"
	"github.com/go-swagger/examples/generated/restapi/operations/user"
)

//go:generate swagger generate server --target ../../generated --name Petstore --spec ../swagger-petstore.json --principal any

func configureFlags(api *operations.PetstoreAPI) {
	// api.CommandLineOptionsGroups = []cmdutils.CommandLineOptionsGroup{ ... }
	_ = api
}

func configureAPI(api *operations.PetstoreAPI) http.Handler {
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
	api.UrlformConsumer = runtime.ByteStreamConsumer()
	api.XMLConsumer = runtime.XMLConsumer()

	api.JSONProducer = runtime.JSONProducer()
	api.XMLProducer = runtime.XMLProducer()

	// Applies when the "api_key" header is set
	api.APIKeyAuth = func(token string) (any, error) {
		_ = token

		return nil, errors.NotImplemented("api key auth (api_key) api_key from header param [api_key] has not yet been implemented")
	}

	// To use the request context, or to add values to it, set APIKeyAuthCtx instead:
	// it takes precedence over APIKeyAuth. Always return a context, also with an error.
	//
	// api.APIKeyAuthCtx = func(ctx context.Context, token string) (context.Context, any, error) {
	//   return ctx, nil, errors.NotImplemented("api key auth (api_key) has not yet been implemented")
	// }

	// Applies when the request has an OAuth2 bearer token
	api.PetstoreAuthAuth = func(token string, scopes []string) (any, error) {
		_ = token
		_ = scopes

		return nil, errors.NotImplemented("oauth2 bearer auth (petstore_auth) has not yet been implemented")
	}

	// To use the request context, or to add values to it, set PetstoreAuthAuthCtx instead:
	// it takes precedence over PetstoreAuthAuth. Always return a context, also with an error.
	//
	// api.PetstoreAuthAuthCtx = func(ctx context.Context, token string, scopes []string) (context.Context, any, error) {
	//   return ctx, nil, errors.NotImplemented("oauth2 bearer auth (petstore_auth) has not yet been implemented")
	// }

	// Set your custom authorizer if needed. Default one is security.Authorized()
	// Expected interface runtime.Authorizer
	//
	// Example:
	// api.APIAuthorizer = security.Authorized()
	// You may change here the memory limit for this multipart form parser. Below is the default (32 MB).
	// pet.UpdatePetWithFormMaxParseMemory = 32 << 20

	api.PetAddPetHandler = pet.AddPetHandlerFunc(func(params pet.AddPetParams, principal any) middleware.Responder {
		_ = params
		_ = principal

		return middleware.NotImplemented("operation pet.AddPet has not yet been implemented")
	})
	api.UserCreateUserHandler = user.CreateUserHandlerFunc(func(params user.CreateUserParams) middleware.Responder {
		_ = params

		return middleware.NotImplemented("operation user.CreateUser has not yet been implemented")
	})
	api.UserCreateUsersWithArrayInputHandler = user.CreateUsersWithArrayInputHandlerFunc(func(params user.CreateUsersWithArrayInputParams) middleware.Responder {
		_ = params

		return middleware.NotImplemented("operation user.CreateUsersWithArrayInput has not yet been implemented")
	})
	api.UserCreateUsersWithListInputHandler = user.CreateUsersWithListInputHandlerFunc(func(params user.CreateUsersWithListInputParams) middleware.Responder {
		_ = params

		return middleware.NotImplemented("operation user.CreateUsersWithListInput has not yet been implemented")
	})
	api.StoreDeleteOrderHandler = store.DeleteOrderHandlerFunc(func(params store.DeleteOrderParams) middleware.Responder {
		_ = params

		return middleware.NotImplemented("operation store.DeleteOrder has not yet been implemented")
	})
	api.PetDeletePetHandler = pet.DeletePetHandlerFunc(func(params pet.DeletePetParams, principal any) middleware.Responder {
		_ = params
		_ = principal

		return middleware.NotImplemented("operation pet.DeletePet has not yet been implemented")
	})
	api.UserDeleteUserHandler = user.DeleteUserHandlerFunc(func(params user.DeleteUserParams) middleware.Responder {
		_ = params

		return middleware.NotImplemented("operation user.DeleteUser has not yet been implemented")
	})
	api.PetFindPetsByStatusHandler = pet.FindPetsByStatusHandlerFunc(func(params pet.FindPetsByStatusParams, principal any) middleware.Responder {
		_ = params
		_ = principal

		return middleware.NotImplemented("operation pet.FindPetsByStatus has not yet been implemented")
	})
	api.PetFindPetsByTagsHandler = pet.FindPetsByTagsHandlerFunc(func(params pet.FindPetsByTagsParams, principal any) middleware.Responder {
		_ = params
		_ = principal

		return middleware.NotImplemented("operation pet.FindPetsByTags has not yet been implemented")
	})
	api.StoreGetOrderByIDHandler = store.GetOrderByIDHandlerFunc(func(params store.GetOrderByIDParams) middleware.Responder {
		_ = params

		return middleware.NotImplemented("operation store.GetOrderByID has not yet been implemented")
	})
	api.PetGetPetByIDHandler = pet.GetPetByIDHandlerFunc(func(params pet.GetPetByIDParams, principal any) middleware.Responder {
		_ = params
		_ = principal

		return middleware.NotImplemented("operation pet.GetPetByID has not yet been implemented")
	})
	api.UserGetUserByNameHandler = user.GetUserByNameHandlerFunc(func(params user.GetUserByNameParams) middleware.Responder {
		_ = params

		return middleware.NotImplemented("operation user.GetUserByName has not yet been implemented")
	})
	api.UserLoginUserHandler = user.LoginUserHandlerFunc(func(params user.LoginUserParams) middleware.Responder {
		_ = params

		return middleware.NotImplemented("operation user.LoginUser has not yet been implemented")
	})
	api.UserLogoutUserHandler = user.LogoutUserHandlerFunc(func(params user.LogoutUserParams) middleware.Responder {
		_ = params

		return middleware.NotImplemented("operation user.LogoutUser has not yet been implemented")
	})
	api.StorePlaceOrderHandler = store.PlaceOrderHandlerFunc(func(params store.PlaceOrderParams) middleware.Responder {
		_ = params

		return middleware.NotImplemented("operation store.PlaceOrder has not yet been implemented")
	})
	api.PetUpdatePetHandler = pet.UpdatePetHandlerFunc(func(params pet.UpdatePetParams, principal any) middleware.Responder {
		_ = params
		_ = principal

		return middleware.NotImplemented("operation pet.UpdatePet has not yet been implemented")
	})
	api.PetUpdatePetWithFormHandler = pet.UpdatePetWithFormHandlerFunc(func(params pet.UpdatePetWithFormParams, principal any) middleware.Responder {
		_ = params
		_ = principal

		return middleware.NotImplemented("operation pet.UpdatePetWithForm has not yet been implemented")
	})
	api.UserUpdateUserHandler = user.UpdateUserHandlerFunc(func(params user.UpdateUserParams) middleware.Responder {
		_ = params

		return middleware.NotImplemented("operation user.UpdateUser has not yet been implemented")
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
