package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"lesson_13/internal/documentstore"
	"lesson_13/internal/protocol"
	"net"
	"os"
	"strings"
)

func main() {
	conn, err := net.Dial("tcp", "localhost:9000")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to connect: %v\n", err)
		os.Exit(1)
	}
	defer conn.Close()

	reader := bufio.NewReader(conn)
	scanner := bufio.NewScanner(os.Stdin)

	fmt.Println("Connected to server. Commands:")
	fmt.Println("  create_collection <name> <primary_key>")
	fmt.Println("  delete_collection <name>")
	fmt.Println("  list_collections")
	fmt.Println("  put <collection> <key> <field1>=<value1> ...")
	fmt.Println("  get <collection> <key>")
	fmt.Println("  delete <collection> <key>")
	fmt.Println("  list <collection>")
	fmt.Println("  create_index <collection> <field>")
	fmt.Println("  delete_index <collection> <field>")
	fmt.Println("  query <collection> <field> [min=<val>] [max=<val>] [desc]")
	fmt.Println("  exit")
	fmt.Println()

	for {
		fmt.Print("> ")
		if !scanner.Scan() {
			break
		}

		input := strings.TrimSpace(scanner.Text())
		if input == "" {
			continue
		}

		if input == "exit" {
			break
		}

		req := parseCommand(input)
		if req == nil {
			fmt.Println("Invalid command")
			continue
		}

		data, _ := json.Marshal(req)
		conn.Write(append(data, '\n'))

		respLine, err := reader.ReadBytes('\n')
		if err != nil {
			fmt.Fprintf(os.Stderr, "Read error: %v\n", err)
			break
		}

		var resp protocol.Response
		json.Unmarshal(respLine, &resp)

		printResponse(resp)
	}
}

func parseCommand(input string) *protocol.Request {
	parts := strings.Fields(input)
	if len(parts) == 0 {
		return nil
	}

	cmd := strings.ToLower(parts[0])

	switch cmd {
	case "create_collection":
		if len(parts) < 3 {
			return nil
		}
		return &protocol.Request{
			Command:        protocol.CmdCreateCollection,
			CollectionName: parts[1],
			PrimaryKey:     parts[2],
		}

	case "delete_collection":
		if len(parts) < 2 {
			return nil
		}
		return &protocol.Request{
			Command:        protocol.CmdDeleteCollection,
			CollectionName: parts[1],
		}

	case "list_collections":
		return &protocol.Request{Command: protocol.CmdListCollections}

	case "put":
		if len(parts) < 4 {
			return nil
		}
		doc := documentstore.Document{
			Fields: make(map[string]documentstore.DocumentField),
		}
		for _, kv := range parts[3:] {
			pair := strings.SplitN(kv, "=", 2)
			if len(pair) == 2 {
				doc.Fields[pair[0]] = documentstore.DocumentField{
					Type:  documentstore.DocumentFieldTypeString,
					Value: pair[1],
				}
			}
		}
		doc.Fields[parts[2]] = documentstore.DocumentField{
			Type:  documentstore.DocumentFieldTypeString,
			Value: parts[2],
		}
		return &protocol.Request{
			Command:        protocol.CmdPutDocument,
			CollectionName: parts[1],
			Document:       &doc,
		}

	case "get":
		if len(parts) < 3 {
			return nil
		}
		return &protocol.Request{
			Command:        protocol.CmdGetDocument,
			CollectionName: parts[1],
			DocumentKey:    parts[2],
		}

	case "delete":
		if len(parts) < 3 {
			return nil
		}
		return &protocol.Request{
			Command:        protocol.CmdDeleteDocument,
			CollectionName: parts[1],
			DocumentKey:    parts[2],
		}

	case "list":
		if len(parts) < 2 {
			return nil
		}
		return &protocol.Request{
			Command:        protocol.CmdListDocuments,
			CollectionName: parts[1],
		}

	case "create_index":
		if len(parts) < 3 {
			return nil
		}
		return &protocol.Request{
			Command:        protocol.CmdCreateIndex,
			CollectionName: parts[1],
			FieldName:      parts[2],
		}

	case "delete_index":
		if len(parts) < 3 {
			return nil
		}
		return &protocol.Request{
			Command:        protocol.CmdDeleteIndex,
			CollectionName: parts[1],
			FieldName:      parts[2],
		}

	case "query":
		if len(parts) < 3 {
			return nil
		}
		params := documentstore.QueryParams{}
		for _, p := range parts[3:] {
			if strings.HasPrefix(p, "min=") {
				val := strings.TrimPrefix(p, "min=")
				params.MinValue = &val
			} else if strings.HasPrefix(p, "max=") {
				val := strings.TrimPrefix(p, "max=")
				params.MaxValue = &val
			} else if p == "desc" {
				params.Desc = true
			}
		}
		return &protocol.Request{
			Command:        protocol.CmdQuery,
			CollectionName: parts[1],
			FieldName:      parts[2],
			QueryParams:    &params,
		}

	default:
		return nil
	}
}

func printResponse(resp protocol.Response) {
	if !resp.Success {
		fmt.Printf("Error: %s\n", resp.Error)
		return
	}

	if resp.Collections != nil {
		fmt.Println("Collections:", resp.Collections)
		return
	}

	if resp.Document != nil {
		printDocument(*resp.Document)
		return
	}

	if resp.Documents != nil {
		fmt.Printf("Found %d documents:\n", len(resp.Documents))
		for _, doc := range resp.Documents {
			printDocument(doc)
		}
		return
	}

	fmt.Println("OK")
}

func printDocument(doc documentstore.Document) {
	for k, v := range doc.Fields {
		fmt.Printf("  %s: %v\n", k, v.Value)
	}
	fmt.Println()
}
