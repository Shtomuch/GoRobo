package documentstore

import "errors"

var (
	ErrDocumentNotFound         = errors.New("document not found")
	ErrCollectionAlreadyExists  = errors.New("collection already exists")
	ErrCollectionNotFound       = errors.New("collection not found")
	ErrUnsupportedDocumentField = errors.New("unsupported document field")
	ErrInvalidDocument          = errors.New("invalid document")
	ErrMissingPrimaryKey        = errors.New("missing primary key field")
	ErrPrimaryKeyNotString      = errors.New("primary key must be string type")
	ErrInvalidPrimaryKey        = errors.New("invalid primary key")
	ErrEmptyCollectionName      = errors.New("collection name cannot be empty")
	ErrNilConfig                = errors.New("collection config cannot be nil")
	ErrIndexAlreadyExists       = errors.New("index already exists")
	ErrIndexNotFound            = errors.New("index not found")
)
