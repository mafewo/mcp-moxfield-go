package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"

	"github.com/mafewo/mcp-moxfield-go/internal/client"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

func main() {
	// Crear el cliente de Moxfield
	moxfieldClient := client.NewClient()

	// Crear el servidor MCP
	s := server.NewMCPServer(
		"Moxfield MCP",
		"1.0.0",
		server.WithLogging(),
	)

	// Herramienta: moxfield_get_deck
	getDeckTool := mcp.NewTool("moxfield_get_deck",
		mcp.WithDescription("Obtiene los detalles completos de un mazo de Moxfield por su ID público."),
		mcp.WithString("publicId"),
	)
	getDeckTool.InputSchema.Required = []string{"publicId"}

	s.AddTool(getDeckTool, func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		args := request.GetArguments()
		publicID, ok := args["publicId"].(string)
		if !ok {
			return mcp.NewToolResultError("publicId es requerido y debe ser un string"), nil
		}

		deck, err := moxfieldClient.GetDeck(publicID)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("Error al obtener el mazo: %v", err)), nil
		}

		jsonData, _ := json.MarshalIndent(deck, "", "  ")
		return mcp.NewToolResultText(string(jsonData)), nil
	})

	// Herramienta: moxfield_list_user_decks
	listDecksTool := mcp.NewTool("moxfield_list_user_decks",
		mcp.WithDescription("Lista los mazos públicos de un usuario específico en Moxfield."),
		mcp.WithString("userName"),
		mcp.WithNumber("pageNumber"),
		mcp.WithNumber("pageSize"),
	)
	listDecksTool.InputSchema.Required = []string{"userName"}

	s.AddTool(listDecksTool, func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		args := request.GetArguments()
		userName, ok := args["userName"].(string)
		if !ok {
			return mcp.NewToolResultError("userName es requerido y debe ser un string"), nil
		}

		pageNumber := 1
		if p, ok := args["pageNumber"].(float64); ok {
			pageNumber = int(p)
		}

		pageSize := 10
		if p, ok := args["pageSize"].(float64); ok {
			pageSize = int(p)
		}

		results, err := moxfieldClient.SearchDecks(userName, pageNumber, pageSize)
		if err != nil {
			return mcp.NewToolResultError(fmt.Sprintf("Error al buscar mazos: %v", err)), nil
		}

		jsonData, _ := json.MarshalIndent(results, "", "  ")
		return mcp.NewToolResultText(string(jsonData)), nil
	})

	// Iniciar el servidor en modo stdio
	if err := server.ServeStdio(s); err != nil {
		log.Printf("Error al iniciar el servidor MCP: %v", err)
		os.Exit(1)
	}
}
