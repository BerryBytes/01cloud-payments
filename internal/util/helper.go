package util

import "net/http"

func GetBoolValue(value *bool) bool {
	if value != nil {
		return *value
	}
	return false
}

func IsV2(r *http.Request) bool {
	apiVersion := r.Header.Get("X-API-VERSION")
	return apiVersion == "v2" || apiVersion == ""
}

func SliceContains(slice []int, value int) bool {
	for _, item := range slice {
		if item == value {
			return true
		}
	}
	return false
}
