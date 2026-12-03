package asset

import (
	"errors"

	"github.com/chengzhx76/go-tools/util"
)

type Asset struct {
	Err error
}

func NewAsset() *Asset {
	return &Asset{}
}

// Deprecated 建议使用 Validate
func (as *Asset) HasError() bool {
	return as.Err != nil
}

func (as *Asset) Validate() bool {
	return as.Err != nil
}

func (as *Asset) IsBlank(str string, err error) {
	if as.Err == nil {
		as.Err = IsBlank(str, err)
	}
}

func (as *Asset) NotBlank(str string, err error) {
	if as.Err == nil {
		as.Err = NotBlank(str, err)
	}
}

func (as *Asset) IsBlankStr(str string, msg string) {
	if as.Err == nil {
		as.Err = IsBlankStr(str, msg)
	}
}

func (as *Asset) NotBlankSlice(strs []string, err error) {
	if as.Err == nil {
		as.Err = NotBlankSlice(strs, err)
	}
}

func (as *Asset) NotBlankStr(str string, msg string) {
	if as.Err == nil {
		as.Err = NotBlankStr(str, msg)
	}
}

func (as *Asset) NotBlankSliceStr(strs []string, msg string) {
	if as.Err == nil {
		as.Err = NotBlankSliceStr(strs, msg)
	}
}

func (as *Asset) IsNil(obj any, err error) {
	if as.Err == nil {
		as.Err = IsNil(obj, err)
	}
}

func (as *Asset) NotNil(obj any, err error) {
	if as.Err == nil {
		as.Err = NotNil(obj, err)
	}
}

func (as *Asset) IsNilStr(obj any, msg string) {
	if as.Err == nil {
		as.Err = IsNilStr(obj, msg)
	}
}

func (as *Asset) NotNilStr(obj any, msg string) {
	if as.Err == nil {
		as.Err = NotNilStr(obj, msg)
	}
}

// ValidEnum 验证uint8是否为枚举值
func (as *Asset) ValidEnumUint8(value uint8, err error, validValues ...uint8) {
	if as.Err == nil {
		as.Err = ValidEnum(value, err, validValues...)
	}
}

func (as *Asset) ValidEnumUint8Str(value uint8, msg string, validValues ...uint8) {
	if as.Err == nil {
		as.Err = ValidEnum(value, errors.New(msg), validValues...)
	}
}

func (as *Asset) IsTrue(bl bool, err error) {
	if as.Err == nil {
		as.Err = IsTrue(bl, err)
	}
}

func (as *Asset) NotTrue(bl bool, err error) {
	if as.Err == nil {
		as.Err = NotTrue(bl, err)
	}
}

func (as *Asset) IsTrueStr(bl bool, msg string) {
	if as.Err == nil {
		as.Err = IsTrueStr(bl, msg)
	}
}

func (as *Asset) NotTrueStr(bl bool, msg string) {
	if as.Err == nil {
		as.Err = NotTrueStr(bl, msg)
	}
}

func (as *Asset) IsEmpty(objs []any, err error) {
	if as.Err == nil {
		as.Err = IsEmpty(objs, err)
	}
}

func (as *Asset) NotEmpty(objs []any, err error) {
	as.NotIsEmpty(objs, err)
}

// Deprecated 建议使用 NotEmpty
func (as *Asset) NotIsEmpty(objs []any, err error) {
	if as.Err == nil {
		as.Err = NotIsEmpty(objs, err)
	}
}

func (as *Asset) IsEmptyStr(objs []any, msg string) {
	if as.Err == nil {
		as.Err = IsEmptyStr(objs, msg)
	}
}

func (as *Asset) NotEmptyStr(objs []any, msg string) {
	as.NotIsEmptyStr(objs, msg)
}

// Deprecated 建议使用 NotEmptyStr
func (as *Asset) NotIsEmptyStr(objs []any, msg string) {
	if as.Err == nil {
		as.Err = NotIsEmptyStr(objs, msg)
	}
}

func (as *Asset) HaveError(obj error) {
	if as.Err == nil {
		as.Err = obj
	}
}

// =======================================================

func IsBlankStr(str string, msg string) error {
	return IsBlank(str, errors.New(msg))
}

func NotBlankStr(str string, msg string) error {
	return NotBlank(str, errors.New(msg))
}

func NotBlankSliceStr(strs []string, msg string) error {
	return NotBlankSlice(strs, errors.New(msg))
}

func IsNilStr(obj any, msg string) error {
	return IsNil(obj, errors.New(msg))
}

func NotNilStr(obj any, msg string) error {
	return NotNil(obj, errors.New(msg))
}

func IsTrueStr(bl bool, msg string) error {
	return IsTrue(bl, errors.New(msg))
}

func NotTrueStr(bl bool, msg string) error {
	return NotTrue(bl, errors.New(msg))
}

func IsEmptyStr(objs []any, msg string) error {
	return IsEmpty(objs, errors.New(msg))
}

func NotIsEmptyStr(objs []any, msg string) error {
	return NotIsEmpty(objs, errors.New(msg))
}

// ==================================================

func IsBlank(str string, err error) error {
	if !util.IsBlank(str) {
		return err
	}
	return nil
}

func NotBlank(str string, err error) error {
	if util.IsBlank(str) {
		return err
	}
	return nil
}

func NotBlankSlice(strs []string, err error) error {
	if len(strs) == 0 {
		return err
	}
	return nil
}

func IsNil(str any, err error) error {
	if !util.IsNil(str) {
		return err
	}
	return nil
}

func NotNil(obj any, err error) error {
	if util.IsNil(obj) {
		return err
	}
	return nil
}

func IsTrue(bl bool, err error) error {
	if !bl {
		return err
	}
	return nil
}

func NotTrue(bl bool, err error) error {
	if bl {
		return err
	}
	return nil
}

func IsEmpty(objs []any, err error) error {
	if len(objs) != 0 {
		return err
	}
	return nil
}

func NotIsEmpty(objs []any, err error) error {
	if len(objs) == 0 {
		return err
	}
	return nil
}

func ValidEnum[T comparable](value T, err error, validValues ...T) error {
	for _, v := range validValues {
		if value == v {
			return nil
		}
	}
	return err
}
