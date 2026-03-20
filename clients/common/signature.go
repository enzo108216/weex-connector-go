package common

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/url"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"time"
)

func CompactJSON(value any) (string, error) {
	if value == nil {
		return "", nil
	}
	payload, err := json.Marshal(value)
	if err != nil {
		return "", &SignatureError{BaseError: BaseError{Message: fmt.Sprintf("failed to marshal JSON: %v", err)}}
	}
	return string(payload), nil
}

func normalizeQueryValue(value any) (string, error) {
	switch typed := value.(type) {
	case bool:
		if typed {
			return "true", nil
		}
		return "false", nil
	case int:
		return strconv.Itoa(typed), nil
	case int8:
		return strconv.FormatInt(int64(typed), 10), nil
	case int16:
		return strconv.FormatInt(int64(typed), 10), nil
	case int32:
		return strconv.FormatInt(int64(typed), 10), nil
	case int64:
		return strconv.FormatInt(typed, 10), nil
	case uint:
		return strconv.FormatUint(uint64(typed), 10), nil
	case uint8:
		return strconv.FormatUint(uint64(typed), 10), nil
	case uint16:
		return strconv.FormatUint(uint64(typed), 10), nil
	case uint32:
		return strconv.FormatUint(uint64(typed), 10), nil
	case uint64:
		return strconv.FormatUint(typed, 10), nil
	case float32:
		return strconv.FormatFloat(float64(typed), 'f', -1, 32), nil
	case float64:
		return strconv.FormatFloat(typed, 'f', -1, 64), nil
	case json.Number:
		return typed.String(), nil
	case string:
		return typed, nil
	case nil:
		return "", nil
	}
	reflected := reflect.ValueOf(value)
	if reflected.IsValid() {
		switch reflected.Kind() {
		case reflect.Map, reflect.Struct:
			return CompactJSON(value)
		}
	}
	return fmt.Sprint(value), nil
}

func appendQueryPairs(target *[]string, key string, value any) error {
	if value == nil {
		return nil
	}
	reflected := reflect.ValueOf(value)
	if reflected.IsValid() && reflected.Kind() == reflect.Ptr {
		if reflected.IsNil() {
			return nil
		}
		return appendQueryPairs(target, key, reflected.Elem().Interface())
	}
	if reflected.IsValid() && (reflected.Kind() == reflect.Slice || reflected.Kind() == reflect.Array) {
		for index := 0; index < reflected.Len(); index++ {
			if err := appendQueryPairs(target, key, reflected.Index(index).Interface()); err != nil {
				return err
			}
		}
		return nil
	}
	normalized, err := normalizeQueryValue(value)
	if err != nil {
		return err
	}
	*target = append(*target, url.QueryEscape(key)+"="+url.QueryEscape(normalized))
	return nil
}

func BuildQuery(params map[string]any) (string, error) {
	if len(params) == 0 {
		return "", nil
	}
	keys := make([]string, 0, len(params))
	for key := range params {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	pairs := make([]string, 0)
	for _, key := range keys {
		if err := appendQueryPairs(&pairs, key, params[key]); err != nil {
			return "", err
		}
	}
	return strings.Join(pairs, "&"), nil
}

func MakeTimestamp() string { return strconv.FormatInt(time.Now().UnixMilli(), 10) }

func SignMessage(secret string, message string) (string, error) {
	if strings.TrimSpace(secret) == "" {
		return "", &SignatureError{BaseError: BaseError{Message: "missing API secret for signing"}}
	}
	mac := hmac.New(sha256.New, []byte(secret))
	if _, err := mac.Write([]byte(message)); err != nil {
		return "", &SignatureError{BaseError: BaseError{Message: fmt.Sprintf("failed to sign request: %v", err)}}
	}
	return base64.StdEncoding.EncodeToString(mac.Sum(nil)), nil
}

func SignRest(secret string, timestamp string, method string, requestPath string, queryString string, bodyText string) (string, error) {
	suffix := ""
	if queryString != "" {
		suffix = "?" + queryString
	}
	return SignMessage(secret, timestamp+strings.ToUpper(method)+requestPath+suffix+bodyText)
}

func SignWebSocketPrivate(secret string, timestamp string, requestPath string) (string, error) {
	path := requestPath
	if strings.TrimSpace(path) == "" {
		path = "/v3/ws/private"
	}
	return SignMessage(secret, timestamp+path)
}
