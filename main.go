package validator

import (
	"errors"
	"fmt"
	"reflect"
	"regexp"
	"strings"
	"sync"
)

// StructLevelError represents validation errors at the struct level.
type StructLevelError struct {
	Errors map[string]error
}

func (e *StructLevelError) Error() string {
	var errs []string
	for k, v := range e.Errors {
		errs = append(errs, fmt.Sprintf("%s: %v", k, v))
	}
	return strings.Join(errs, "; ")
}

type FieldInfo struct {
	Name string
	Tags []string
}

type StructMetadata struct {
	Fields []FieldInfo
}

type Validator struct {
	cache sync.Map // map[reflect.Type]*StructMetadata
}

func New() *Validator {
	return &Validator{}
}

var (
	emailRegex   = regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)
	numericRegex = regexp.MustCompile(`^[0-9]+$`)
)

func (v *Validator) Struct(s interface{}) error {
	val := reflect.ValueOf(s)
	if val.Kind() == reflect.Ptr {
		val = val.Elem()
	}
	if val.Kind() != reflect.Struct {
		return errors.New("value must be a struct")
	}

	t := val.Type()
	var meta *StructMetadata

	// To prevent cache collisions and memory leaks for dynamically generated structs
	// (which have an empty name), we do not cache anonymous/dynamic structs.
	if t.Name() != "" {
		if cached, ok := v.cache.Load(t); ok {
			meta = cached.(*StructMetadata)
		}
	}

	if meta == nil {
		meta = &StructMetadata{}
		for i := 0; i < t.NumField(); i++ {
			field := t.Field(i)
			tag := field.Tag.Get("validate")
			if tag != "" {
				tags := strings.Split(tag, ",")
				meta.Fields = append(meta.Fields, FieldInfo{
					Name: field.Name,
					Tags: tags,
				})
			}
		}
		if t.Name() != "" {
			v.cache.Store(t, meta)
		}
	}

	errs := make(map[string]error)
	for _, fieldInfo := range meta.Fields {
		fVal := val.FieldByName(fieldInfo.Name)
		if !fVal.IsValid() {
			continue
		}
		strVal := fmt.Sprintf("%v", fVal.Interface())
		for _, tag := range fieldInfo.Tags {
			switch tag {
			case "required":
				if strVal == "" {
					errs[fieldInfo.Name] = fmt.Errorf("field %s is required", fieldInfo.Name)
				}
			case "email":
				if !emailRegex.MatchString(strVal) {
					errs[fieldInfo.Name] = fmt.Errorf("field %s must be a valid email", fieldInfo.Name)
				}
			case "numeric":
				if !numericRegex.MatchString(strVal) {
					errs[fieldInfo.Name] = fmt.Errorf("field %s must be numeric", fieldInfo.Name)
				}
			}
		}
	}

	if len(errs) > 0 {
		return &StructLevelError{Errors: errs}
	}
	return nil
}