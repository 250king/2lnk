package httpapi

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

const (
	maxBodyBytes       = 1 << 20
	maxURLLength       = 2048
	maxPasswordLength  = 256
	defaultListLimit   = 20
	maxListLimit       = 100
	maxUserIDLength    = 128
	slugValidationText = "slug must be 1-64 characters using letters, digits, '-' or '_'"
)

var slugPattern = regexp.MustCompile(`^[A-Za-z0-9_-]{1,64}$`)

type nullableField[T any] struct {
	Set   bool
	Value *T
}

func (f *nullableField[T]) UnmarshalJSON(data []byte) error {
	f.Set = true
	if string(bytes.TrimSpace(data)) == "null" {
		f.Value = nil
		return nil
	}

	var value T
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	f.Value = &value
	return nil
}

func decodeJSON(c *gin.Context, dst any) error {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxBodyBytes)

	decoder := json.NewDecoder(c.Request.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(dst); err != nil {
		var maxBytesErr *http.MaxBytesError
		if errors.As(err, &maxBytesErr) {
			return errRequestTooLarge
		}
		return err
	}

	if err := decoder.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return errors.New("request body must contain a single JSON object")
	}
	return nil
}

var errRequestTooLarge = errors.New("request body too large")

func validateURL(raw string) (string, error) {
	value := strings.TrimSpace(raw)
	if value == "" {
		return "", errors.New("url is required")
	}
	if len(value) > maxURLLength {
		return "", fmt.Errorf("url must be at most %d characters", maxURLLength)
	}
	if strings.ContainsAny(value, " \t\r\n") {
		return "", errors.New("url must be a valid http or https URL")
	}

	parsed, err := url.Parse(value)
	if err != nil {
		return "", errors.New("url must be a valid http or https URL")
	}
	scheme := strings.ToLower(parsed.Scheme)
	if (scheme != "http" && scheme != "https") || parsed.Host == "" {
		return "", errors.New("url must be a valid http or https URL")
	}
	return value, nil
}

func validateSlug(slug string) error {
	if !slugPattern.MatchString(slug) {
		return errors.New(slugValidationText)
	}
	return nil
}

func validatePassword(password string) error {
	if password == "" {
		return errors.New("password must not be empty; use null to clear it")
	}
	if len(password) > maxPasswordLength {
		return fmt.Errorf("password must be at most %d characters", maxPasswordLength)
	}
	return nil
}

func parsePagination(c *gin.Context) (limit, offset int, err error) {
	limit = defaultListLimit
	offset = 0

	if raw := strings.TrimSpace(c.Query("limit")); raw != "" {
		value, parseErr := strconv.Atoi(raw)
		if parseErr != nil || value < 1 || value > maxListLimit {
			return 0, 0, fmt.Errorf("limit must be an integer between 1 and %d", maxListLimit)
		}
		limit = value
	}

	if raw := strings.TrimSpace(c.Query("offset")); raw != "" {
		value, parseErr := strconv.Atoi(raw)
		if parseErr != nil || value < 0 {
			return 0, 0, errors.New("offset must be a non-negative integer")
		}
		offset = value
	}

	return limit, offset, nil
}
