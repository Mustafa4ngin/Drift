package stdlib

import (
	"strings"

	"github.com/Mustafa4ngin/Drift/pkg/object"
)

func builtinJoin(args ...object.Object) object.Object {
	if len(args) != 2 {
		return errObj("join: expected 2 arguments (array, separator), got %d", len(args))
	}
	arr, ok := args[0].(*object.Array)
	if !ok {
		return errObj("join: first argument must be array")
	}
	sep, ok := args[1].(*object.String)
	if !ok {
		return errObj("join: second argument must be string")
	}
	parts := make([]string, len(arr.Elements))
	for i, el := range arr.Elements {
		parts[i] = el.Inspect()
	}
	return &object.String{Value: strings.Join(parts, sep.Value)}
}

func builtinSplit(args ...object.Object) object.Object {
	if len(args) != 2 {
		return errObj("split: expected 2 arguments (string, separator), got %d", len(args))
	}
	s, ok := args[0].(*object.String)
	if !ok {
		return errObj("split: first argument must be string")
	}
	sep, ok := args[1].(*object.String)
	if !ok {
		return errObj("split: second argument must be string")
	}
	parts := strings.Split(s.Value, sep.Value)
	elems := make([]object.Object, len(parts))
	for i, p := range parts {
		elems[i] = &object.String{Value: p}
	}
	return &object.Array{Elements: elems}
}

func builtinTrim(args ...object.Object) object.Object {
	if len(args) != 1 {
		return errObj("trim: expected 1 argument, got %d", len(args))
	}
	s, ok := args[0].(*object.String)
	if !ok {
		return errObj("trim: argument must be string")
	}
	return &object.String{Value: strings.TrimSpace(s.Value)}
}

func builtinUpper(args ...object.Object) object.Object {
	if len(args) != 1 {
		return errObj("upper: expected 1 argument, got %d", len(args))
	}
	s, ok := args[0].(*object.String)
	if !ok {
		return errObj("upper: argument must be string")
	}
	return &object.String{Value: strings.ToUpper(s.Value)}
}

func builtinLower(args ...object.Object) object.Object {
	if len(args) != 1 {
		return errObj("lower: expected 1 argument, got %d", len(args))
	}
	s, ok := args[0].(*object.String)
	if !ok {
		return errObj("lower: argument must be string")
	}
	return &object.String{Value: strings.ToLower(s.Value)}
}

func builtinReplace(args ...object.Object) object.Object {
	if len(args) != 3 {
		return errObj("replace: expected 3 arguments (string, old, new), got %d", len(args))
	}
	s, ok := args[0].(*object.String)
	if !ok {
		return errObj("replace: first argument must be string")
	}
	old, ok := args[1].(*object.String)
	if !ok {
		return errObj("replace: second argument must be string")
	}
	newS, ok := args[2].(*object.String)
	if !ok {
		return errObj("replace: third argument must be string")
	}
	return &object.String{Value: strings.ReplaceAll(s.Value, old.Value, newS.Value)}
}

func builtinStartsWith(args ...object.Object) object.Object {
	if len(args) != 2 {
		return errObj("starts_with: expected 2 arguments, got %d", len(args))
	}
	s, ok := args[0].(*object.String)
	if !ok {
		return errObj("starts_with: first argument must be string")
	}
	prefix, ok := args[1].(*object.String)
	if !ok {
		return errObj("starts_with: second argument must be string")
	}
	return object.NativeBool(strings.HasPrefix(s.Value, prefix.Value))
}

func builtinEndsWith(args ...object.Object) object.Object {
	if len(args) != 2 {
		return errObj("ends_with: expected 2 arguments, got %d", len(args))
	}
	s, ok := args[0].(*object.String)
	if !ok {
		return errObj("ends_with: first argument must be string")
	}
	suffix, ok := args[1].(*object.String)
	if !ok {
		return errObj("ends_with: second argument must be string")
	}
	return object.NativeBool(strings.HasSuffix(s.Value, suffix.Value))
}

func builtinChars(args ...object.Object) object.Object {
	if len(args) != 1 {
		return errObj("chars: expected 1 argument, got %d", len(args))
	}
	s, ok := args[0].(*object.String)
	if !ok {
		return errObj("chars: argument must be string")
	}
	runes := []rune(s.Value)
	elems := make([]object.Object, len(runes))
	for i, r := range runes {
		elems[i] = &object.String{Value: string(r)}
	}
	return &object.Array{Elements: elems}
}