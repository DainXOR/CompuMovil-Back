package db

import (
	"errors"
	"strings"

	"fmt"
	"time"

	"github.com/DainXOR/go-logger"
	"github.com/DainXOR/go-utils/collections"
	"github.com/DainXOR/go-utils/version"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/v2/bson"
)

// Later will see how to use this interface to
// simplify the code on the db interface layer.
//
// To implement this interface, a model must
// define a method TableName that returns the name of the database table
// and a method IsEmpty that checks if the object is empty.
// Yes, that's it, nothing else is required.
type ModelInterface interface {
	TableName() string
	IsZero() bool
	//CreationDate() DBDateTime
	//UpdateDate() DBDateTime
	//DeleteDate() DBDateTime
}

type OID = bson.ObjectID
type DateTime = time.Time

type iID struct{}

var ID iID

func (iID) ToPrimitive(id any) (primitive.ObjectID, error) {
	switch v := id.(type) {
	case string:
		return primitive.ObjectIDFromHex(v)
	case primitive.ObjectID:
		return v, nil
	case bson.ObjectID:
		return primitive.ObjectIDFromHex(v.Hex())
	default:
		return primitive.NilObjectID, fmt.Errorf("unsupported type for ToPrimitive: %T", id)
	}
}
func (iID) ToBson(id any) (bson.ObjectID, error) {
	switch v := id.(type) {
	case string:
		return bson.ObjectIDFromHex(v)
	case primitive.ObjectID:
		return bson.ObjectIDFromHex(v.Hex())
	case bson.ObjectID:
		return v, nil
	default:
		return bson.NilObjectID, fmt.Errorf("unsupported type for ToBson: %T", id)
	}
}

// Change this if you decide to change the ID type in the database
func (iID) ToDB(id any) (OID, error) {
	return ID.ToBson(id)
}

func (iID) Ensure(id string, result *OID, idName string) bool {
	if id == "" {
		logger.Warning("Missing required field:", idName)
		return false
	}

	idObj, err := ID.ToDB(id)
	if err != nil {
		logger.Warning("Failed to convert", idName, "to ObjectID:", err)
		return false
	}

	*result = idObj
	return true
}
func (iID) OmitEmpty(id string, result *OID, idName string) bool {
	if id == "" {
		return true
	}

	idObj, err := ID.ToDB(id)
	if err != nil {
		logger.Warning("Failed to convert", idName, "to ObjectID:", err)
		return false
	}

	*result = idObj
	return true
}

type iTime struct{}

// Unified time handling for models.
// If you want to change the time type used, first update the Time struct "DBDateTime".
// Then update the methods in the iTime struct accordingly.
var Time iTime

func (iTime) Now() DateTime {
	return time.Now()
}

// This is not necessarily the unix epoch or a 0 date or any other starting point, but rather default "empty" value used in the application.
func (iTime) Zero() DateTime {
	return time.Time{}
}

func (iTime) Format() string {
	return "02-01-2006T15:04" // DD-MM-YYYYTHH:MM
}

func (iTime) Parse(date string) (DateTime, error) {
	parsedTime, err := time.Parse(Time.Format(), date)
	if err != nil {
		return Time.Zero(), err
	}
	return parsedTime, nil
}

type iFilters struct {
}

var Filter iFilters

type FilterPart = bson.E
type FilterObject = bson.D

var timeValues = []string{
	"created",
	"updated",
	"deleted",
}

func (iFilters) dateFormatString() string {
	return "02-01-2006T15:04"
}
func (iFilters) dateFormatLetters() string {
	dateString := strings.Replace(Filter.dateFormatString(), "02", "dd", 1)
	dateString = strings.Replace(dateString, "01", "MM", 1)
	dateString = strings.Replace(dateString, "04", "mm", 1)
	dateString = strings.Replace(dateString, "06", "yy", 1)
	dateString = strings.Replace(dateString, "20yy", "yyyy", 1)

	if strings.Contains(dateString, "15") {
		dateString = strings.Replace(dateString, "15", "HH", 1)
	} else {
		dateString = strings.Replace(dateString, "03", "HH", 1)
	}

	return dateString
}

// If you want to change how the filter key-value pairs are created, modify this function.
func (iFilters) parse(name string, values []string) (FilterPart, error) {
	logger.Debugf("Filter for %s: %#v", name, values)

	if name == "_id" || strings.HasPrefix(name, "id_") {
		oid, err := ID.ToDB(values[0])

		if err != nil {
			return FilterPart{}, err
		} else {
			return FilterPart{Key: name, Value: oid}, nil
		}
	}

	if len(values) == 1 {
		return FilterPart{Key: name, Value: values[0]}, nil
	}

	dateFirst, err := Time.Parse(values[0])
	if err != nil {
		logger.Warning("Failed to parse date:", err)
		logger.Warningf("Format should be %s (e.g., %s)", Filter.dateFormatLetters(), Filter.dateFormatString())
		return FilterPart{}, err
	}

	dateLast, err := Time.Parse(values[1])
	if err != nil {
		logger.Warning("Failed to parse date:", err)
		logger.Warningf("Format should be %s (e.g., %s)", Filter.dateFormatLetters(), Filter.dateFormatString())
		return FilterPart{}, err
	}

	if dateFirst.Compare(dateLast) > 0 {
		auxDate := dateFirst
		dateFirst = dateLast
		dateLast = auxDate
	}

	logger.Lava(version.V("0.2.0"), "Using mongoDB specific syntax for date ranges.")

	// { "created_at": { "$gte": ISODate("2025-06-29T01:32:45.401+00:00"), "$lte": ISODate("2025-07-29T01:32:45.401+00:00") } }
	// { "created_at": { "$gte": ISODate("2025-06-29T00:00:00Z"), "$lte": ISODate("2025-07-29T23:59:59Z") } }
	if collections.Any(timeValues, func(s string) bool { return name == s }) {
		return FilterPart{Key: name + "_at", Value: bson.M{"$gte": dateFirst, "$lte": dateLast}}, nil

	} else if name == "date" {
		return FilterPart{}, errors.New("unsupported filter")
		// return FilterPart{Key: name, Value: bson.M{"$gte": dateFirst, "$lte": dateLast}}, nil
	}

	return FilterPart{}, errors.New("unsupported filter")
}

// If you want to filter out certain query parameters, modify this function.
func (iFilters) skip(_ string, _ []string) bool {
	return false
}

// Returns a filter object from the given query parameters.
// If you want to change how the filter is created or the type, modify this function.
// Make sure to modify the corresponding aliases used if needed.
func (iFilters) Create(filterValues map[string][]string) FilterObject {
	var filter FilterObject
	for key, vals := range filterValues {
		if Filter.skip(key, vals) {
			continue
		}

		part, err := Filter.parse(key, vals)
		if err != nil {
			logger.Warning("Failed to parse filter part:", err)
			continue
		}
		filter = append(filter, part)
	}
	return filter
}
func (iFilters) Add(filter FilterObject, name string, value []string) FilterObject {
	part, err := Filter.parse(name, value)
	if err != nil {
		return filter
	}
	filter = append(filter, part)
	return filter
}
func (iFilters) AddPart(filter FilterObject, part FilterPart) FilterObject {
	filter = append(filter, part)
	return filter
}
func (iFilters) Merge(filter1, filter2 FilterObject) FilterObject {
	return append(filter1, filter2...)
}

func (iFilters) Empty() FilterObject {
	return FilterObject{}
}

func (iFilters) Of(name string, value any) FilterPart {
	return FilterPart{Key: name, Value: value} // Generic filter by field name and value
}
func (iFilters) ID(id OID) FilterPart {
	return FilterPart{Key: "_id", Value: id} // Filter by ID
}
func (iFilters) IDOf(idName string, id OID) FilterPart {
	return FilterPart{Key: "id_" + idName, Value: id} // Filter by ID with custom field name
}
func (iFilters) NotDeleted() FilterPart {
	return FilterPart{Key: "deleted_at", Value: Time.Zero()} // Filter to exclude deleted records
}
func (iFilters) Deleted() FilterPart {
	return FilterPart{Key: "deleted_at", Value: bson.M{"$ne": Time.Zero()}} // Filter to include deleted records
}

type iUpdate struct{}

var Update iUpdate

type UpdateType = bson.M

func (iUpdate) Delete() UpdateType {
	return UpdateType{"$set": bson.M{"deleted_at": Time.Now()}} // Soft delete
}

// Helper methods to be able to do this process with a map method with no need to declare an anonymous function every time
func InterfaceTo[T ModelInterface](a ModelInterface) T {
	return a.(T)
}
func ToInterface[T ModelInterface](a T) ModelInterface {
	return a
}
