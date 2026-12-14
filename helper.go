package gojsonq

import (
	"errors"
	"fmt"
	"reflect"
	"sort"
	"strconv"
	"strings"
)

func abs(i int) int {
	if i < 0 {
		i = -1 * i
	}
	return i
}

func isIndex(in string) bool {
	return strings.HasPrefix(in, "[") && strings.HasSuffix(in, "]")
}

func getIndex(in string) (int, error) {
	if !isIndex(in) {
		return -1, fmt.Errorf("invalid index")
	}
	is := strings.TrimLeft(in, "[")
	is = strings.TrimRight(is, "]")
	oint, err := strconv.Atoi(is)
	if err != nil {
		return -1, err
	}
	return oint, nil
}

func toString(v interface{}) string {
	return fmt.Sprintf("%v", v)
}

// toFloat64 converts interface{} value to float64 if value is numeric else return false
func toFloat64(v interface{}) (float64, bool) {
	var f float64
	flag := true
	// as Go convert the json Numeric value to float64
	switch u := v.(type) {
	case int:
		f = float64(u)
	case int8:
		f = float64(u)
	case int16:
		f = float64(u)
	case int32:
		f = float64(u)
	case int64:
		f = float64(u)
	case uint:
		f = float64(u)
	case uint8:
		f = float64(u)
	case uint16:
		f = float64(u)
	case uint32:
		f = float64(u)
	case uint64:
		f = float64(u)
	case float32:
		f = float64(u)
	case float64:
		f = u
	default:
		flag = false
	}
	return f, flag
}

// sortList sorts a list of interfaces
func sortList(list []interface{}, asc bool) []interface{} {
	var ss []string
	var ff []float64
	var result []interface{}
	for _, v := range list {
		// sort elements for string
		if sv, ok := v.(string); ok {
			ss = append(ss, sv)
		}
		// sort elements for float64
		if fv, ok := v.(float64); ok {
			ff = append(ff, fv)
		}
	}

	if len(ss) > 0 {
		if asc {
			sort.Strings(ss)
		} else {
			sort.Sort(sort.Reverse(sort.StringSlice(ss)))
		}
		for _, v := range ss {
			result = append(result, v)
		}
	}
	if len(ff) > 0 {
		if asc {
			sort.Float64s(ff)
		} else {
			sort.Sort(sort.Reverse(sort.Float64Slice(ff)))
		}
		for _, v := range ff {
			result = append(result, v)
		}
	}
	return result
}

type sortMap struct {
	key       string
	desc      bool
	separator string
	errs      []error
}

// Sort sorts a slice of maps using stable ordering and cached sort keys.
func (s *sortMap) Sort(data interface{}) {
	list := reflect.ValueOf(data)
	if !list.IsValid() || list.Kind() != reflect.Slice {
		return
	}
	if s.separator == "" {
		s.separator = defaultSeparator
	}

	keys := make([]interface{}, list.Len())
	nested := strings.Contains(s.key, s.separator)
	order := make([]int, list.Len())
	for i := 0; i < list.Len(); i++ {
		order[i] = i
		item := list.Index(i).Interface()
		if nested {
			value, err := getNestedValue(item, s.key, s.separator)
			if err != nil {
				s.errs = append(s.errs, err)
			}
			keys[i] = value
			continue
		}
		if object, ok := item.(map[string]interface{}); ok {
			keys[i] = object[s.key]
		}
	}

	sort.SliceStable(order, func(i, j int) bool {
		return s.compare(keys[order[i]], keys[order[j]])
	})
	sorted := reflect.MakeSlice(list.Type(), list.Len(), list.Len())
	for i, index := range order {
		sorted.Index(i).Set(list.Index(index))
	}
	reflect.Copy(list, sorted)
}

// compare compare two values
func (s *sortMap) compare(x, y interface{}) (res bool) {
	if mfv, ok := x.(float64); ok {
		if mvy, oky := y.(float64); oky {
			if s.desc {
				return mfv > mvy
			}
			res = mfv < mvy
		}
	}

	if mfv, ok := x.(string); ok {
		if mvy, oky := y.(string); oky {
			if s.desc {
				return mfv > mvy
			}
			res = mfv < mvy
		}
	}

	return
}

// getNestedValue fetch nested value from node
func getNestedValue(input interface{}, node, separator string) (interface{}, error) {
	return getNestedValueParts(input, strings.Split(node, separator))
}

func getNestedValueParts(input interface{}, parts []string) (interface{}, error) {
	for _, n := range parts {
		if isIndex(n) {
			// find slice/array
			if arr, ok := input.([]interface{}); ok {
				indx, err := getIndex(n)
				if err != nil {
					return input, err
				}
				arrLen := len(arr)
				if indx < 0 || indx >= arrLen {
					return empty, errors.New("empty array")
				}
				input = arr[indx]
			}
		} else {
			// find in map
			validNode := false
			if mp, ok := input.(map[string]interface{}); ok {
				input, ok = mp[n]
				validNode = ok
			}

			// find in group data
			if mp, ok := input.(map[string][]interface{}); ok {
				input, ok = mp[n]
				validNode = ok
			}

			if !validNode {
				return empty, fmt.Errorf("invalid node name %s", n)
			}
		}
	}

	return input, nil
}

// makeAlias provide syntactic suger. when provide Property name as "user.name as userName"
// it return userName as output and pure node name like: "user.name".
// If "user.name" does not use "as" clause then it'll return "user.name", "user.name"
func makeAlias(in, separator string) (string, string) {
	const alias = " as "
	in = strings.Replace(in, " As ", alias, -1)
	in = strings.Replace(in, " AS ", alias, -1)

	if strings.Contains(in, alias) {
		ss := strings.Split(in, alias)
		return strings.TrimSpace(ss[0]), strings.TrimSpace(ss[1])
	}

	if strings.Contains(in, separator) {
		ss := strings.Split(in, separator)
		return in, ss[len(ss)-1]
	}

	return in, in
}

// length return length of strings/array/map
func length(v interface{}) (int, error) {
	switch val := v.(type) {
	case string:
		return len(val), nil
	case []interface{}:
		return len(val), nil
	case map[string]interface{}:
		return len(val), nil
	default:
		return -1, errors.New("invalid type for length")
	}
}
