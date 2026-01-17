package protocol

import "lesson_12/internal/documentstore"

type CommandType string

const (
	CmdCreateCollection CommandType = "CREATE_COLLECTION"
	CmdDeleteCollection CommandType = "DELETE_COLLECTION"
	CmdListCollections  CommandType = "LIST_COLLECTIONS"
	CmdPutDocument      CommandType = "PUT_DOCUMENT"
	CmdGetDocument      CommandType = "GET_DOCUMENT"
	CmdDeleteDocument   CommandType = "DELETE_DOCUMENT"
	CmdListDocuments    CommandType = "LIST_DOCUMENTS"
	CmdCreateIndex      CommandType = "CREATE_INDEX"
	CmdDeleteIndex      CommandType = "DELETE_INDEX"
	CmdQuery            CommandType = "QUERY"
)

type Request struct {
	Command        CommandType                    `json:"command"`
	CollectionName string                         `json:"collection_name,omitempty"`
	PrimaryKey     string                         `json:"primary_key,omitempty"`
	DocumentKey    string                         `json:"document_key,omitempty"`
	Document       *documentstore.Document        `json:"document,omitempty"`
	FieldName      string                         `json:"field_name,omitempty"`
	QueryParams    *documentstore.QueryParams     `json:"query_params,omitempty"`
}

type Response struct {
	Success     bool                       `json:"success"`
	Error       string                     `json:"error,omitempty"`
	Document    *documentstore.Document    `json:"document,omitempty"`
	Documents   []documentstore.Document   `json:"documents,omitempty"`
	Collections []string                   `json:"collections,omitempty"`
}
