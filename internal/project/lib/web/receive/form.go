package receive

import (
	"errors"
	"fmt"
	"mime/multipart"
	"net/http"
	"reflect"
	"strconv"
	"sync"
)

var FormMetadataCache = map[reflect.Type][]*FormFieldMetadata{}
var FormMetadataCacheMutex sync.Mutex

// Form reads the next multipart form or url encoded form message from the
// client and stores it in the value pointed to by value.
func Form(r *http.Request, val any) (err error) {
	mul := true
	if r.Form == nil && r.MultipartForm == nil {
		if err = r.ParseMultipartForm(FormMaxSize); err != nil {
			if errors.Is(err, http.ErrNotMultipart) {
				mul = false
				err = nil
			} else {
				return
			}
		}
	}
	el := reflect.ValueOf(val)
	if el.Kind() != reflect.Pointer {
		err = errors.New("form value must be a pointer")
		return
	}
	el = el.Elem()
	ty := el.Type()
	var ok bool
	var ca []*FormFieldMetadata
	if ca, ok = FormMetadataCache[ty]; !ok {
		c := el.NumField()
		ca = make([]*FormFieldMetadata, c)
		for idx := range c {
			fld := ty.Field(idx)
			var key string
			if tag := fld.Tag.Get("form"); tag != "" {
				key = tag
			} else {
				if tag = fld.Tag.Get("json"); tag != "" {
					key = tag
				} else {
					key = fld.Name
				}
			}
			rv := el.Field(idx)
			if rv.Kind() == reflect.Pointer {
				rv = rv.Elem()
			}
			var met *FormFieldMetadata
			if fld.IsExported() {
				met = &FormFieldMetadata{
					Key:       key,
					Exported:  true,
					Value:     rv,
					Reference: rv.Interface(),
				}
			} else {
				met = &FormFieldMetadata{
					Key:      key,
					Exported: false,
					Value:    rv,
				}
			}
			ca[idx] = met
		}
		FormMetadataCacheMutex.Lock()
		FormMetadataCache[ty] = ca
		FormMetadataCacheMutex.Unlock()
	}
	for idx, met := range ca {
		if !met.Exported {
			continue
		}
		var ptr any
		switch met.Reference.(type) {
		case string:
			ptr = r.Form.Get(met.Key)
		case []byte:
			ptr = []byte(r.Form.Get(met.Key))
		case bool:
			txt := r.Form.Get(met.Key)
			if txt == "" {
				continue
			}
			if ptr, err = strconv.ParseBool(txt); err != nil {
				err = errors.New("form value is not a valid bool")
				return
			}
		case []bool:
			its := r.Form[met.Key]
			loc := make([]bool, len(its))
			for jdx, it := range its {
				var ok bool
				if ok, err = strconv.ParseBool(it); err != nil {
					err = errors.New("form value is not a valid bool")
					return
				}
				loc[jdx] = ok
			}
			ptr = loc
		case uint:
			txt := r.Form.Get(met.Key)
			if txt == "" {
				continue
			}
			var tmp uint64
			if tmp, err = strconv.ParseUint(txt, 10, 64); err != nil {
				err = errors.New("form value is not a valid uint")
				return
			}
			ptr = uint(tmp)
		case []uint:
			its := r.Form[met.Key]
			loc := make([]uint, len(its))
			for jdx, it := range its {
				var tmp uint64
				if tmp, err = strconv.ParseUint(it, 10, 64); err != nil {
					err = errors.New("form value is not a valid uint")
					return
				}
				loc[jdx] = uint(tmp)
			}
			ptr = loc
		case uint32:
			txt := r.Form.Get(met.Key)
			if txt == "" {
				continue
			}
			var tmp uint64
			if tmp, err = strconv.ParseUint(txt, 10, 32); err != nil {
				err = errors.New("form value is not a valid uint32")
				return
			}
			ptr = uint32(tmp)
		case []uint32:
			its := r.Form[met.Key]
			loc := make([]uint32, len(its))
			for jdx, it := range its {
				var tmp uint64
				if tmp, err = strconv.ParseUint(it, 10, 32); err != nil {
					err = errors.New("form value is not a valid uint32")
					return
				}
				loc[jdx] = uint32(tmp)
			}
			ptr = loc
		case uint64:
			txt := r.Form.Get(met.Key)
			if txt == "" {
				continue
			}
			if ptr, err = strconv.ParseUint(txt, 10, 64); err != nil {
				err = errors.New("form value is not a valid uint64")
				return
			}
		case []uint64:
			its := r.Form[met.Key]
			loc := make([]uint64, len(its))
			for jdx, it := range its {
				var tmp uint64
				if tmp, err = strconv.ParseUint(it, 10, 64); err != nil {
					err = errors.New("form value is not a valid uint64")
					return
				}
				loc[jdx] = tmp
			}
			ptr = loc
		case int:
			txt := r.Form.Get(met.Key)
			if txt == "" {
				continue
			}
			var tmp int64
			if tmp, err = strconv.ParseInt(txt, 10, 64); err != nil {
				err = errors.New("form value is not a valid int")
				return
			}
			ptr = int(tmp)
		case []int:
			its := r.Form[met.Key]
			loc := make([]int, len(its))
			for jdx, it := range its {
				var tmp int64
				if tmp, err = strconv.ParseInt(it, 10, 64); err != nil {
					err = errors.New("form value is not a valid int")
					return
				}
				loc[jdx] = int(tmp)
			}
			ptr = loc
		case int32:
			txt := r.Form.Get(met.Key)
			if txt == "" {
				continue
			}
			var tmp int64
			if tmp, err = strconv.ParseInt(txt, 10, 32); err != nil {
				err = errors.New("form value is not a valid int32")
				return
			}
			ptr = int32(tmp)
		case []int32:
			its := r.Form[met.Key]
			loc := make([]int32, len(its))
			for jdx, it := range its {
				var tmp int64
				if tmp, err = strconv.ParseInt(it, 10, 32); err != nil {
					err = errors.New("form value is not a valid int32")
					return
				}
				loc[jdx] = int32(tmp)
			}
			ptr = loc
		case int64:
			txt := r.Form.Get(met.Key)
			if txt == "" {
				continue
			}
			if ptr, err = strconv.ParseInt(txt, 10, 64); err != nil {
				err = errors.New("form value is not a valid int64")
				return
			}
		case []int64:
			its := r.Form[met.Key]
			loc := make([]int64, len(its))
			for jdx, it := range its {
				var tmp int64
				if tmp, err = strconv.ParseInt(it, 10, 64); err != nil {
					err = errors.New("form value is not a valid int64")
					return
				}
				loc[jdx] = tmp
			}
			ptr = loc
		case float32:
			txt := r.Form.Get(met.Key)
			if txt == "" {
				continue
			}
			var tmp float64
			if tmp, err = strconv.ParseFloat(txt, 32); err != nil {
				err = errors.New("form value is not a valid float32")
				return
			}
			ptr = float32(tmp)
		case []float32:
			its := r.Form[met.Key]
			loc := make([]float32, len(its))
			for jdx, it := range its {
				var tmp float64
				if tmp, err = strconv.ParseFloat(it, 32); err != nil {
					err = errors.New("form value is not a valid float32")
					return
				}
				loc[jdx] = float32(tmp)
			}
			ptr = loc
		case float64:
			txt := r.Form.Get(met.Key)
			if txt == "" {
				continue
			}
			if ptr, err = strconv.ParseFloat(txt, 64); err != nil {
				err = errors.New("form value is not a valid float64")
				return
			}
		case []float64:
			its := r.Form[met.Key]
			loc := make([]float64, len(its))
			for jdx, it := range its {
				var tmp float64
				if tmp, err = strconv.ParseFloat(it, 64); err != nil {
					err = errors.New("form value is not a valid float64")
					return
				}
				loc[jdx] = tmp
			}
			ptr = loc
		case multipart.FileHeader:
			if !mul {
				err = errors.New("could not parse file in form because it is not multipart")
				return
			}
			if hds := r.MultipartForm.File[met.Key]; len(hds) > 0 {
				ptr = *hds[0]
			}
		case []multipart.FileHeader:
			if !mul {
				err = errors.New("could not parse file in form because it is not multipart")
				return
			}
			if hds := r.MultipartForm.File[met.Key]; len(hds) > 0 {
				lcs := make([]multipart.FileHeader, len(hds))
				for jdx, hdr := range hds {
					lcs[jdx] = *hdr
				}
				ptr = lcs
			}
		default:
			err = fmt.Errorf("unknown form value type for key %s", met.Key)
			return
		}
		if ptr != nil {
			el.Field(idx).Set(reflect.ValueOf(ptr))
		}
	}
	return
}
