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
	ErrMarshalFailed            = errors.New("failed to marshal document")
	ErrUnmarshalFailed          = errors.New("failed to unmarshal document")
	ErrNilDocument              = errors.New("document cannot be nil")
	ErrNilOutput                = errors.New("output cannot be nil")
	ErrOutputNotPointer         = errors.New("output must be a pointer")
	ErrIndexAlreadyExists       = errors.New("index already exists")
	ErrIndexNotFound            = errors.New("index not found")
)
