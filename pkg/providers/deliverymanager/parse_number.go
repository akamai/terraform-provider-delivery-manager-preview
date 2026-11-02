package deliverymanager

import (
	"encoding/json"
	"errors"
	"fmt"
)

/*
 * Converts a number value from json.Number to int64
 */
func parseNumber(value interface{}) (int64, error) {
	number, ok := value.(json.Number)
	if ok {
		number64, err := number.Int64()
		if err == nil {
			return number64, nil
		} else {
			return -1, err
		}
	} else {
		return -1, errors.New(fmt.Sprintf("Invalid version %+v", value))
	}
}

/*
 * Converts a version value from json.Number to int64
 */
func parseVersion(value interface{}) (int64, error) {
	return parseNumber(value)
}
