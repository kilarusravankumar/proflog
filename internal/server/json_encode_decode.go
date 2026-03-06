package server

import (
	"encoding/json"
	"fmt"
	"net/http"
)

func jsonEncode[T any](w http.ResponseWriter, status int, obj T) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	err := json.NewEncoder(w).Encode(obj)
	if err != nil {
		fmt.Printf("failed to encode : %v \n", obj)
	}
}

func jsonDecode[T any](r *http.Request) (T, error) {
	var obj T
	err := json.NewDecoder(r.Body).Decode(&obj)
	if err != nil {
		return obj, fmt.Errorf("error occured while decoding %v \n", r.Body)
	}
	return obj, nil
}
