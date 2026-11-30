package claude

import (
	"fmt"
	"maps"
	"net/url"
	"reflect"
	"slices"
	"strconv"
	"strings"

	"github.com/QuantumNous/new-api/relaykit/relayconvert/kitutil"
)

var objectCombinators = []string{"oneOf", "anyOf", "allOf"}

type toolObjectFields struct {
	properties map[string]any
	required   []string
	additional any
	// An omitted additionalProperties contributes no type hint for a named
	// parameter in another branch. Preserve explicit hints across nested unions
	// even when an open branch lets arbitrary unknown keys through.
	namedFallback any
}

// FunctionParametersToInputSchema builds the object schema for a Claude tool.
// Claude rejects top-level combinators. Project their object branches onto the
// tool's fields and report the rewritten keys for the conversion loss policy.
func FunctionParametersToInputSchema(params map[string]any) (map[string]any, []string, error) {
	schema := make(map[string]any, len(params)+2)
	maps.Copy(schema, params)
	if schema["type"] == nil {
		schema["type"] = "object"
	}
	if schema["properties"] == nil {
		schema["properties"] = map[string]any{}
	}
	var flattened []string
	for _, key := range objectCombinators {
		if _, exists := schema[key]; exists {
			flattened = append(flattened, key)
		}
	}
	if len(flattened) == 0 {
		return schema, nil, nil
	}

	// Go callers can supply typed slices and maps as well as decoded JSON.
	normalized, err := kitutil.Any2Type[map[string]any](schema)
	if err != nil {
		return nil, nil, fmt.Errorf("invalid object schema: %w", err)
	}
	fields, err := projectToolObject(normalized, "")
	if err != nil {
		return nil, nil, err
	}
	for _, key := range flattened {
		delete(schema, key)
	}
	schema["type"] = "object"
	schema["properties"] = fields.properties
	if len(fields.required) > 0 {
		schema["required"] = fields.required
	} else {
		delete(schema, "required")
	}
	if fields.additional != nil {
		schema["additionalProperties"] = fields.additional
	} else {
		delete(schema, "additionalProperties")
	}
	// Check references against the positions in the emitted schema, including
	// parameters introduced by nested branches and typed additionalProperties.
	projected, err := kitutil.Any2Type[map[string]any](schema)
	if err != nil {
		return nil, nil, err
	}
	if err := checkLocalSchemaReferences(projected); err != nil {
		return nil, nil, err
	}
	return schema, flattened, nil
}

func projectToolObject(node map[string]any, path string) (toolObjectFields, error) {
	var fields toolObjectFields
	if path != "" {
		// These keywords belong to the branch object itself. Discarding its
		// location would lose a reference scope or a constraint on whole arguments.
		for _, key := range []string{"$defs", "definitions", "$id", "id", "$anchor", "$dynamicAnchor", "$recursiveAnchor", "$ref", "$dynamicRef", "$recursiveRef", "$schema", "patternProperties", "propertyNames", "unevaluatedProperties", "dependentSchemas", "dependentRequired", "dependencies", "if", "then", "else", "not", "const", "enum", "minProperties", "maxProperties"} {
			if _, exists := node[key]; exists {
				return fields, fmt.Errorf("%s%s cannot be preserved when flattening this branch", path, key)
			}
		}
	}
	if raw, exists := node["type"]; exists {
		if raw != "object" && !reflect.DeepEqual(raw, []any{"object"}) {
			return fields, fmt.Errorf("%stype must describe an object when flattening a tool schema", path)
		}
	}
	if raw, exists := node["properties"]; exists {
		var ok bool
		if fields.properties, ok = raw.(map[string]any); !ok {
			return fields, fmt.Errorf("%sproperties must be an object", path)
		}
	}
	if raw, exists := node["required"]; exists {
		names, ok := raw.([]any)
		if !ok {
			return fields, fmt.Errorf("%srequired must be an array of names", path)
		}
		for i, item := range names {
			name, ok := item.(string)
			if !ok {
				return fields, fmt.Errorf("%srequired[%d] must be a string", path, i)
			}
			fields.required = appendMissingNames(fields.required, name)
		}
	}
	if value, exists := node["additionalProperties"]; exists {
		switch value.(type) {
		case bool, map[string]any:
			fields.additional = value
			// Root patterns remain in place and can match newly lifted names. Its
			// additionalProperties applies only to names outside all such patterns.
			if _, hasPatterns := node["patternProperties"]; !hasPatterns {
				fields.namedFallback = value
			}
		default:
			return fields, fmt.Errorf("%sadditionalProperties must be a boolean or a schema object", path)
		}
	}

	conjuncts := []toolObjectFields{fields}
	for _, key := range objectCombinators {
		raw, exists := node[key]
		if !exists {
			continue
		}
		array, ok := raw.([]any)
		if !ok || len(array) == 0 {
			return fields, fmt.Errorf("%s%s must contain at least one object schema", path, key)
		}
		branches := make([]toolObjectFields, 0, len(array))
		for i, element := range array {
			branchPath := fmt.Sprintf("%s%s[%d]", path, key, i)
			object, ok := element.(map[string]any)
			if !ok {
				return fields, fmt.Errorf("%s must be an object schema", branchPath)
			}
			branch, err := projectToolObject(object, branchPath+".")
			if err != nil {
				return fields, err
			}
			branches = append(branches, branch)
		}
		if key == "allOf" {
			conjuncts = append(conjuncts, branches...)
		} else {
			conjuncts = append(conjuncts, combineObjectFields("anyOf", branches))
		}
	}
	return combineObjectFields("allOf", conjuncts), nil
}

func combineObjectFields(op string, parts []toolObjectFields) toolObjectFields {
	combined := toolObjectFields{properties: map[string]any{}}
	variants := map[string][]any{}
	for _, part := range parts {
		for name := range part.properties {
			variants[name] = nil
		}
		for _, name := range part.required {
			if op == "anyOf" || (part.namedFallback != nil && part.namedFallback != false) {
				variants[name] = nil
			}
		}
	}
	var additional, namedFallbacks []any
	var implicitlyOpen bool
	for i, part := range parts {
		for name, property := range part.properties {
			variants[name] = appendDistinctSchemas(variants[name], property)
		}
		if part.namedFallback == nil && op == "anyOf" {
			// A required-only parameter accepts any value in this alternative.
			for _, name := range part.required {
				if _, declared := part.properties[name]; !declared {
					variants[name] = appendDistinctSchemas(variants[name], true)
				}
			}
		}
		if part.namedFallback != nil {
			namedFallbacks = appendDistinctSchemas(namedFallbacks, part.namedFallback)
			// A closed branch offers no extra type for a parameter declared in
			// another branch. A typed or explicitly open branch does.
			if part.namedFallback != false {
				for name := range variants {
					if _, declared := part.properties[name]; !declared {
						variants[name] = appendDistinctSchemas(variants[name], part.namedFallback)
					}
				}
			}
		}
		if part.additional == nil {
			implicitlyOpen = true
		} else {
			additional = appendDistinctSchemas(additional, part.additional)
		}
		if op == "allOf" || i == 0 {
			combined.required = appendMissingNames(combined.required, part.required...)
		} else {
			combined.required = slices.DeleteFunc(combined.required, func(name string) bool {
				return !slices.Contains(part.required, name)
			})
		}
	}
	for name, schemas := range variants {
		if len(schemas) > 0 {
			combined.properties[name] = combineSchemas(op, schemas)
		}
	}
	if len(additional) > 0 && (op == "allOf" || !implicitlyOpen) {
		combined.additional = combineSchemas(op, additional)
	}
	if len(namedFallbacks) > 0 {
		combined.namedFallback = combineSchemas(op, namedFallbacks)
	}
	return combined
}

func appendMissingNames(names []string, more ...string) []string {
	for _, name := range more {
		if !slices.Contains(names, name) {
			names = append(names, name)
		}
	}
	return names
}

func appendDistinctSchemas(schemas []any, more ...any) []any {
	for _, schema := range more {
		if !slices.ContainsFunc(schemas, func(existing any) bool { return reflect.DeepEqual(existing, schema) }) {
			schemas = append(schemas, schema)
		}
	}
	return schemas
}

func combineSchemas(key string, schemas []any) any {
	identity := key == "allOf"
	if slices.ContainsFunc(schemas, func(value any) bool { return value == !identity }) {
		return !identity
	}
	schemas = slices.DeleteFunc(schemas, func(value any) bool { return value == identity })
	switch len(schemas) {
	case 0:
		return identity
	case 1:
		return schemas[0]
	default:
		return map[string]any{key: schemas}
	}
}

// Schema resources with their own $id resolve local fragments against that
// subschema. Collect anchors before checking references so forward references
// work independently of property iteration order.
type toolSchemaResource struct {
	object  map[string]any
	id      string
	anchors map[string]bool
}

type toolSchemaReference struct {
	resource              *toolSchemaResource
	value, fragment, path string
}

func checkLocalSchemaReferences(schema map[string]any) error {
	var refs []toolSchemaReference
	collectLocalSchemaReferences(schema, nil, "", &refs)
	for _, ref := range refs {
		fragment, err := url.PathUnescape(ref.fragment)
		valid := fragment == "" || ref.resource.anchors[fragment]
		if strings.HasPrefix(fragment, "/") {
			valid = schemaPointerExists(ref.resource.object, fragment)
		}
		if err != nil || !valid {
			return fmt.Errorf("%s %q does not resolve in the flattened tool schema", ref.path, ref.value)
		}
	}
	return nil
}

// Only traverse schema-valued keywords. An object in a default or examples
// may contain a literal $ref, and arbitrary property names are also data.
func collectLocalSchemaReferences(value any, resource *toolSchemaResource, path string, refs *[]toolSchemaReference) {
	if array, ok := value.([]any); ok {
		for index, item := range array {
			collectLocalSchemaReferences(item, resource, fmt.Sprintf("%s[%d].", strings.TrimSuffix(path, "."), index), refs)
		}
		return
	}
	node, ok := value.(map[string]any)
	if !ok {
		return
	}
	id, _ := node["$id"].(string)
	if id == "" {
		id, _ = node["id"].(string)
	}
	baseID, namedAnchor, _ := strings.Cut(id, "#")
	if resource == nil || baseID != "" {
		resource = &toolSchemaResource{object: node, id: baseID, anchors: map[string]bool{}}
	}
	if namedAnchor != "" {
		resource.anchors[namedAnchor] = true
	}
	for _, key := range []string{"$anchor", "$dynamicAnchor"} {
		if name, ok := node[key].(string); ok {
			resource.anchors[name] = true
		}
	}
	for _, key := range []string{"$ref", "$dynamicRef", "$recursiveRef"} {
		if ref, ok := node[key].(string); ok {
			base, fragment, found := strings.Cut(ref, "#")
			if found && (base == "" || base == resource.id) {
				*refs = append(*refs, toolSchemaReference{resource: resource, value: ref, fragment: fragment, path: path + key})
			}
		}
	}
	for key, child := range node {
		switch key {
		case "properties", "patternProperties", "$defs", "definitions", "dependentSchemas", "dependencies":
			children, _ := child.(map[string]any)
			for name, property := range children {
				collectLocalSchemaReferences(property, resource, path+key+"."+name+".", refs)
			}
		case "oneOf", "anyOf", "allOf", "not", "if", "then", "else", "items", "prefixItems", "additionalItems", "contains", "additionalProperties", "propertyNames", "unevaluatedProperties", "unevaluatedItems", "contentSchema":
			collectLocalSchemaReferences(child, resource, path+key+".", refs)
		}
	}
}

func schemaPointerExists(resource map[string]any, pointer string) bool {
	var value any = resource
	for _, token := range strings.Split(pointer[1:], "/") {
		key := strings.ReplaceAll(strings.ReplaceAll(token, "~1", "/"), "~0", "~")
		switch node := value.(type) {
		case map[string]any:
			var exists bool
			value, exists = node[key]
			if !exists {
				return false
			}
		case []any:
			index, err := strconv.Atoi(key)
			if err != nil || index < 0 || index >= len(node) || strconv.Itoa(index) != key {
				return false
			}
			value = node[index]
		default:
			return false
		}
	}
	return true
}
