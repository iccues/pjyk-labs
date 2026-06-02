package handler

import (
	"client/graph"

	graphqlhandler "github.com/99designs/gqlgen/graphql/handler"
	"github.com/99designs/gqlgen/graphql/handler/extension"
	"github.com/99designs/gqlgen/graphql/handler/transport"
	"github.com/99designs/gqlgen/graphql/playground"
	"github.com/gin-gonic/gin"
)

func RegisterGraphQLRoutes(r *gin.Engine) {
	srv := graphqlhandler.New(
		graph.NewExecutableSchema(graph.Config{Resolvers: &graph.Resolver{}}),
	)
	srv.AddTransport(transport.Options{})
	srv.AddTransport(transport.POST{})
	srv.Use(extension.Introspection{})

	r.POST("/api/graphql", gin.WrapH(srv))
	r.GET("/api/graphiql", gin.WrapH(playground.Handler("GraphQL playground", "/api/graphql")))
}
