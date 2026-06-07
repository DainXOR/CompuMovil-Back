package db

import (
	"errors"

	"github.com/DainXOR/go-utils/datatypes"
)

type dbError struct{}

var Err dbError
var (
	errNotFound       = errors.New("document not found")
	errNotModified    = errors.New("document not modified")
	errNotDeleted     = errors.New("document not deleted")
	errAlreadyExists  = errors.New("document already exists")
	errInvalidInput   = errors.New("invalid input")
	errInternal       = errors.New("internal server error")
	errNotImplemented = errors.New("not implemented")
)

func (dbError) NotFound() error       { return errNotFound }
func (dbError) NotModified() error    { return errNotModified }
func (dbError) NotDeleted() error     { return errNotDeleted }
func (dbError) AlreadyExists() error  { return errAlreadyExists }
func (dbError) InvalidInput() error   { return errInvalidInput }
func (dbError) Internal() error       { return errInternal }
func (dbError) NotImplemented() error { return errNotImplemented }

/*
Database Accessor Interface

Provides a standard interface for database operations.
This interface outlines the methods required for handling a database
through the common DB object in configs package.

You can check the implementation of the mongo accessor (mongo_db.go) as an example.
*/
type InterfaceDBAccessor interface {
	Connect(dbName, connectionString string) error
	Disconnect() error
	Migrate(models ...ModelInterface) error

	CreateFilter(filter ...datatypes.SPair[string]) any

	InsertOne(element ModelInterface) datatypes.Result[OID]
	InsertMany(elements ...ModelInterface) datatypes.Result[[]OID]

	FindOne(filter any, model ModelInterface) datatypes.Result[ModelInterface]
	FindMany(filter any, model ModelInterface) datatypes.Result[[]ModelInterface]

	UpdateOne(filter any, update ModelInterface) error
	UpdateMany(filter any, update ModelInterface) error

	PatchOne(filter any, update ModelInterface) error
	PatchMany(filter any, update ModelInterface) error

	SoftDeleteOne(filter any, model ModelInterface) error
	SoftDeleteMany(filter any, model ModelInterface) error

	PermanentDeleteOne(filter any, model ModelInterface) error
	PermanentDeleteMany(filter any, model ModelInterface) error

	// NextSequence atomically increments and returns a named sequence counter.
	NextSequence(name string) (int64, error)
}
