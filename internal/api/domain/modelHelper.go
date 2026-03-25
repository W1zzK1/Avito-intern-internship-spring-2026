package domain

import (
	"database/sql/driver"
	"encoding/json"

	"github.com/lib/pq"
)

// IntArray - кастомный тип для работы с массивами int
type IntArray []int

// Scan реализует интерфейс sql.Scanner
func (a *IntArray) Scan(src interface{}) error {
	var arr pq.Int64Array
	if err := arr.Scan(src); err != nil {
		return err
	}

	*a = make([]int, len(arr))
	for i, v := range arr {
		(*a)[i] = int(v)
	}
	return nil
}

// Value реализует интерфейс driver.Valuer
func (a IntArray) Value() (driver.Value, error) {
	if a == nil {
		return nil, nil
	}

	arr := make(pq.Int64Array, len(a))
	for i, v := range a {
		arr[i] = int64(v)
	}
	return arr.Value()
}

// MarshalJSON для правильной сериализации в JSON
func (a IntArray) MarshalJSON() ([]byte, error) {
	return json.Marshal([]int(a))
}

// UnmarshalJSON для правильной десериализации из JSON
func (a *IntArray) UnmarshalJSON(data []byte) error {
	var arr []int
	if err := json.Unmarshal(data, &arr); err != nil {
		return err
	}
	*a = arr
	return nil
}
