package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"lesson_13/internal/documentstore"
	"lesson_13/internal/protocol"
	"net"
	"os"
)

var store = documentstore.NewStore()

func main() {
	listener, err := net.Listen("tcp", ":9000")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to start server: %v\n", err)
		os.Exit(1)
	}
	defer listener.Close()

	fmt.Println("Server listening on :9000")

	for {
		conn, err := listener.Accept()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Accept error: %v\n", err)
			continue
		}

		go handleConnection(conn)
	}
}

func handleConnection(conn net.Conn) {
	defer conn.Close()

	reader := bufio.NewReader(conn)

	for {
		line, err := reader.ReadBytes('\n')
		if err != nil {
			return
		}

		var req protocol.Request
		if err := json.Unmarshal(line, &req); err != nil {
			sendResponse(conn, protocol.Response{Success: false, Error: "invalid request format"})
			continue
		}

		resp := handleRequest(req)
		sendResponse(conn, resp)
	}
}

func handleRequest(req protocol.Request) protocol.Response {
	switch req.Command {
	case protocol.CmdCreateCollection:
		return handleCreateCollection(req)
	case protocol.CmdDeleteCollection:
		return handleDeleteCollection(req)
	case protocol.CmdListCollections:
		return handleListCollections()
	case protocol.CmdPutDocument:
		return handlePutDocument(req)
	case protocol.CmdGetDocument:
		return handleGetDocument(req)
	case protocol.CmdDeleteDocument:
		return handleDeleteDocument(req)
	case protocol.CmdListDocuments:
		return handleListDocuments(req)
	case protocol.CmdCreateIndex:
		return handleCreateIndex(req)
	case protocol.CmdDeleteIndex:
		return handleDeleteIndex(req)
	case protocol.CmdQuery:
		return handleQuery(req)
	default:
		return protocol.Response{Success: false, Error: "unknown command"}
	}
}

func handleCreateCollection(req protocol.Request) protocol.Response {
	_, err := store.CreateCollection(req.CollectionName, &documentstore.CollectionConfig{
		PrimaryKey: req.PrimaryKey,
	})
	if err != nil {
		return protocol.Response{Success: false, Error: err.Error()}
	}
	return protocol.Response{Success: true}
}

func handleDeleteCollection(req protocol.Request) protocol.Response {
	if err := store.DeleteCollection(req.CollectionName); err != nil {
		return protocol.Response{Success: false, Error: err.Error()}
	}
	return protocol.Response{Success: true}
}

func handleListCollections() protocol.Response {
	collections := store.ListCollections()
	return protocol.Response{Success: true, Collections: collections}
}

func handlePutDocument(req protocol.Request) protocol.Response {
	col, err := store.GetCollection(req.CollectionName)
	if err != nil {
		return protocol.Response{Success: false, Error: err.Error()}
	}

	if req.Document == nil {
		return protocol.Response{Success: false, Error: "document is required"}
	}

	if err := col.Put(*req.Document); err != nil {
		return protocol.Response{Success: false, Error: err.Error()}
	}

	return protocol.Response{Success: true}
}

func handleGetDocument(req protocol.Request) protocol.Response {
	col, err := store.GetCollection(req.CollectionName)
	if err != nil {
		return protocol.Response{Success: false, Error: err.Error()}
	}

	doc, err := col.Get(req.DocumentKey)
	if err != nil {
		return protocol.Response{Success: false, Error: err.Error()}
	}

	return protocol.Response{Success: true, Document: doc}
}

func handleDeleteDocument(req protocol.Request) protocol.Response {
	col, err := store.GetCollection(req.CollectionName)
	if err != nil {
		return protocol.Response{Success: false, Error: err.Error()}
	}

	if err := col.Delete(req.DocumentKey); err != nil {
		return protocol.Response{Success: false, Error: err.Error()}
	}

	return protocol.Response{Success: true}
}

func handleListDocuments(req protocol.Request) protocol.Response {
	col, err := store.GetCollection(req.CollectionName)
	if err != nil {
		return protocol.Response{Success: false, Error: err.Error()}
	}

	docs := col.List()
	return protocol.Response{Success: true, Documents: docs}
}

func handleCreateIndex(req protocol.Request) protocol.Response {
	col, err := store.GetCollection(req.CollectionName)
	if err != nil {
		return protocol.Response{Success: false, Error: err.Error()}
	}

	if err := col.CreateIndex(req.FieldName); err != nil {
		return protocol.Response{Success: false, Error: err.Error()}
	}

	return protocol.Response{Success: true}
}

func handleDeleteIndex(req protocol.Request) protocol.Response {
	col, err := store.GetCollection(req.CollectionName)
	if err != nil {
		return protocol.Response{Success: false, Error: err.Error()}
	}

	if err := col.DeleteIndex(req.FieldName); err != nil {
		return protocol.Response{Success: false, Error: err.Error()}
	}

	return protocol.Response{Success: true}
}

func handleQuery(req protocol.Request) protocol.Response {
	col, err := store.GetCollection(req.CollectionName)
	if err != nil {
		return protocol.Response{Success: false, Error: err.Error()}
	}

	params := documentstore.QueryParams{}
	if req.QueryParams != nil {
		params = *req.QueryParams
	}

	docs, err := col.Query(req.FieldName, params)
	if err != nil {
		return protocol.Response{Success: false, Error: err.Error()}
	}

	return protocol.Response{Success: true, Documents: docs}
}

func sendResponse(conn net.Conn, resp protocol.Response) {
	data, _ := json.Marshal(resp)
	conn.Write(append(data, '\n'))
}
