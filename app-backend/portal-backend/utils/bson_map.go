package utils

import "go.mongodb.org/mongo-driver/bson"

func GetStringFromMap(m bson.M, key string) string {
	if val, ok := m[key]; ok {
		if str, ok := val.(string); ok {
			return str
		}
	}
	return ""
}

func GetMapFromMap(m bson.M, key string) map[string]interface{} {
	if val, ok := m[key]; ok {
		if mapVal, ok := val.(map[string]interface{}); ok {
			return mapVal
		}
		if doc, ok := val.(bson.M); ok {
			result := make(map[string]interface{})
			for k, v := range doc {
				result[k] = v
			}
			return result
		}
	}
	return make(map[string]interface{})
}

