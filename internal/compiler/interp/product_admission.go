package interp

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/szTheory/schway/internal/compiler/core"
)

func validateLocalProductFactsWithLimit(program core.Program, rawCells, closureCells, forcedLimit int) (core.ProductWorkMeter, error) {
	reservedCells := rawCells + closureCells
	limit := core.ProductWorkLimit(reservedCells)
	if forcedLimit > 0 {
		limit = forcedLimit
	}
	work := core.NewProductWorkMeter(limit)
	if !work.Observe(reservedCells) {
		return work, fmt.Errorf("interp.product_limit: raw product pass exceeds the charged-work bound")
	}
	limitError := func() (core.ProductWorkMeter, error) {
		return work, fmt.Errorf("interp.product_limit: product indexing or semantic validation exceeds the charged-work bound")
	}
	products := make(map[string]core.ProductType, len(program.ProductTypes))
	productNames := make(map[string]bool, len(program.ProductTypes))
	fieldNames := make(map[string]map[string]bool, len(program.ProductTypes))
	nominalNames := make(map[string]bool, len(program.ProductTypes))
	for _, product := range program.ProductTypes {
		if !work.Observe(1) {
			return limitError()
		}
		if !work.Observe(len(product.Fields)) {
			return limitError()
		}
		key := product.Module + "\x00" + product.Name
		if product.ID == "" || product.Module == "" || product.Name == "" || product.ID != "s1:"+product.Module+":record:"+product.Name || len(product.Fields) == 0 || len(product.Fields) > core.MaxProductFields || nominalNames[key] {
			return work, fmt.Errorf("interp.product_declaration_invalid: %s", product.ID)
		}
		if _, duplicate := products[product.ID]; duplicate {
			return work, fmt.Errorf("interp.product_declaration_invalid: duplicate identity %s", product.ID)
		}
		labels := make(map[string]bool, len(product.Fields))
		for _, field := range product.Fields {
			if field.Name == "" || field.Type != "U64" || labels[field.Name] {
				return work, fmt.Errorf("interp.product_declaration_invalid: field in %s", product.ID)
			}
			labels[field.Name] = true
		}
		nominalNames[key], productNames[product.Name] = true, true
		products[product.ID], fieldNames[product.ID] = product, labels
	}
	if len(products) > 0 && program.Schema != core.Schema1 {
		return work, fmt.Errorf("interp.product_declaration_invalid: product facts require lang.core/1")
	}
	wantedUnits := make(map[string]bool, len(program.TypeImports))
	for _, imported := range program.TypeImports {
		if !work.Observe(1) {
			return limitError()
		}
		wantedUnits[imported.From] = true
	}
	units := map[string]bool{"": true}
	for _, function := range program.Functions {
		if wantedUnits[function.Module] {
			units[function.Module] = true
		}
	}
	visible := make(map[string]bool, len(program.TypeImports))
	seenImports := make(map[string]bool, len(program.TypeImports))
	previous := core.ModuleTypeImport{}
	for index, imported := range program.TypeImports {
		if !work.Observe(1) {
			return limitError()
		}
		product, known := products[imported.TypeID]
		ordered := index == 0 || previous.From < imported.From || previous.From == imported.From && (previous.Module < imported.Module || previous.Module == imported.Module && previous.Name < imported.Name)
		key := imported.From + "\x00" + imported.Name
		if !units[imported.From] || imported.From == imported.Module || imported.Module == "" || imported.Name == "" || !ordered || seenImports[key] || !known || !product.Exported || product.Module != imported.Module || product.Name != imported.Name || product.ID != "s1:"+imported.Module+":record:"+imported.Name {
			return work, fmt.Errorf("interp.product_import_invalid: %s", imported.TypeID)
		}
		seenImports[key] = true
		visible[imported.From+"\x00"+imported.TypeID] = true
		previous = imported
	}
	isVisible := func(function core.Function, product core.ProductType) bool {
		module := function.Module
		if module == "" {
			module = program.Module
		}
		return module == product.Module || product.Exported && visible[function.Module+"\x00"+product.ID]
	}
	checkReference := func(function core.Function, typeID string) error {
		product, ok := products[typeID]
		if !ok {
			if productRef(typeID) || productNames[typeID] {
				return fmt.Errorf("interp.product_import_missing: unknown nominal type %s", typeID)
			}
			return nil
		}
		if !work.Observe(1) {
			return fmt.Errorf("interp.product_limit: product reference validation exceeds the charged-work bound")
		}
		if !isVisible(function, product) {
			return fmt.Errorf("interp.product_import_missing: %s", product.ID)
		}
		return nil
	}
	for _, function := range program.Functions {
		if product, ok := products[function.Parameter.Type]; ok || productNames[function.Parameter.Type] {
			if ok {
				if !work.Observe(1) {
					return limitError()
				}
				_ = product
			}
			return work, fmt.Errorf("interp.product_parameter_unsupported: %s", function.ID)
		}
		if err := checkReference(function, function.ReturnType); err != nil {
			return work, err
		}
		if function.Linear == nil {
			if _, productReturn := products[function.ReturnType]; productReturn {
				return work, fmt.Errorf("interp.product_return_missing_facts: %s", function.ID)
			}
			continue
		}
		for factIndex, fact := range function.Linear.Types {
			product, ok := products[fact.Shape.Constructor]
			if !ok {
				if productRef(fact.Shape.Constructor) || productNames[fact.Shape.Constructor] {
					return work, fmt.Errorf("interp.product_ability_invalid: unknown nominal type %s", fact.Shape.Constructor)
				}
				continue
			}
			if !work.Observe(1) {
				return limitError()
			}
			if fact.ID != indexedProductTypeID(function.ID, factIndex) || !isVisible(function, product) || len(fact.Shape.Arguments) != 0 || !u64ProductAbilities(fact) {
				return work, fmt.Errorf("interp.product_ability_invalid: %s", fact.ID)
			}
		}
		for _, operation := range function.Linear.Operations {
			payload := operation.ProductID != "" || operation.ProductField != "" || len(operation.ProductFields) > 0
			if productRef(operation.TypeID) {
				if !work.Observe(1) {
					return limitError()
				}
				if err := checkReference(function, operation.TypeID); err != nil {
					return work, err
				}
			}
			if !payload {
				continue
			}
			if !work.Observe(1) || !work.Observe(len(operation.ProductFields)) {
				return limitError()
			}
			product, known := products[operation.ProductID]
			if !known || !isVisible(function, product) {
				return work, fmt.Errorf("interp.product_import_missing: %s", operation.ProductID)
			}
			switch operation.Kind {
			case core.OpConstructProduct:
				target, targetOK := indexedProductPlace(function, operation.TargetID)
				targetFact, targetFactOK := indexedProductTypeFact(function, target.TypeID)
				if operation.ProductField != "" || len(operation.ProductFields) != len(product.Fields) || !targetOK || target.Mutable || target.ID == function.Parameter.ID || !targetFactOK || target.TypeID != operation.TypeID || targetFact.Shape.Constructor != product.ID || len(targetFact.Shape.Arguments) != 0 {
					return work, fmt.Errorf("interp.product_operation_invalid: %s", operation.ID)
				}
				for index, value := range operation.ProductFields {
					source, sourceOK := indexedProductPlace(function, value.PlaceID)
					sourceFact, sourceFactOK := indexedProductTypeFact(function, source.TypeID)
					if value.Name != product.Fields[index].Name || !sourceOK || !sourceFactOK || sourceFact.Shape.Constructor != "U64" || len(sourceFact.Shape.Arguments) != 0 {
						return work, fmt.Errorf("interp.product_operation_invalid: %s", operation.ID)
					}
				}
			case core.OpProjectProduct:
				source, sourceOK := indexedProductPlace(function, operation.SourceID)
				sourceFact, sourceFactOK := indexedProductTypeFact(function, source.TypeID)
				target, targetOK := indexedProductPlace(function, operation.TargetID)
				targetFact, targetFactOK := indexedProductTypeFact(function, target.TypeID)
				if operation.ProductField == "" || len(operation.ProductFields) != 0 || !fieldNames[product.ID][operation.ProductField] || !sourceOK || !sourceFactOK || sourceFact.Shape.Constructor != product.ID || len(sourceFact.Shape.Arguments) != 0 || !targetOK || !targetFactOK || targetFact.Shape.Constructor != "U64" || len(targetFact.Shape.Arguments) != 0 || target.TypeID != operation.TypeID {
					return work, fmt.Errorf("interp.product_operation_invalid: %s", operation.ID)
				}
			default:
				return work, fmt.Errorf("interp.product_payload_kind: %s", operation.ID)
			}
		}
	}
	return work, nil
}

func u64ProductAbilities(fact core.TypeFact) bool {
	want := [...]core.Ability{core.AbilityCopy, core.AbilityDrop, core.AbilityShare, core.AbilitySend, core.AbilityEscape}
	if len(fact.Abilities) != len(want) || len(fact.NegativeWitnesses) != 0 {
		return false
	}
	for index, ability := range want {
		if fact.Abilities[index] != ability {
			return false
		}
	}
	return true
}

func productRef(value string) bool {
	return strings.HasPrefix(value, "s1:") && strings.Contains(value, ":record:")
}

func indexedProductTypeID(functionID string, index int) string {
	return functionID + ":type:" + strconv.Itoa(index)
}

func indexedProductTypeFact(function core.Function, id string) (core.TypeFact, bool) {
	if function.Linear == nil {
		return core.TypeFact{}, false
	}
	prefix := function.ID + ":type:"
	if !strings.HasPrefix(id, prefix) {
		return core.TypeFact{}, false
	}
	index, err := strconv.Atoi(strings.TrimPrefix(id, prefix))
	if err != nil || index < 0 || index >= len(function.Linear.Types) || indexedProductTypeID(function.ID, index) != id {
		return core.TypeFact{}, false
	}
	fact := function.Linear.Types[index]
	return fact, fact.ID == id
}

func indexedProductPlace(function core.Function, id string) (core.Place, bool) {
	if function.Linear == nil {
		return core.Place{}, false
	}
	prefix := function.ID + ":place:"
	if !strings.HasPrefix(id, prefix) {
		return core.Place{}, false
	}
	index, err := strconv.Atoi(strings.TrimPrefix(id, prefix))
	if err != nil || index < 0 || index >= len(function.Linear.Places) || function.ID+":place:"+strconv.Itoa(index) != id {
		return core.Place{}, false
	}
	place := function.Linear.Places[index]
	return place, place.ID == id
}
