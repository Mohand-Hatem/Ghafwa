package catalog

import (
	"math"
	"regexp"
	"slices"
	"sort"
)

// The specs and options columns are JSONB and accept anything, so the keys and
// values each category allows are listed here. Values are stable English keys
// (the website translates them). A new category needs its rules added here.

type rule struct {
	required bool
	valid    func(value any) bool
}

type categoryRule struct {
	options map[string]rule // differ between variants of one product
	specs   map[string]rule // describe the whole product
}

var (
	mattressSizes = oneOf("100x195", "120x195", "120x200", "140x195", "140x200", "160x195", "160x200", "180x200", "200x200")
	anySize       = matches(`^[1-9][0-9]{1,2}x[1-9][0-9]{1,2}$`)
	wordKey       = matches(`^[a-z]+(_[a-z]+)*$`)
	firmness      = oneOf("soft", "medium", "firm")
)

// categoryRules is keyed by the category slug.
var categoryRules = map[string]categoryRule{
	"mattresses": {
		options: map[string]rule{
			"size":      {required: true, valid: mattressSizes},
			"height_cm": {required: true, valid: intBetween(10, 40)},
		},
		specs: map[string]rule{
			"type":           {valid: oneOf("bonnell_spring", "pocket_spring", "foam", "latex")},
			"materials":      {valid: listOf(oneOf("memory_foam", "high_density_foam", "latex", "cotton"))},
			"firmness":       {valid: firmness},
			"warranty_years": {valid: intBetween(0, 25)},
		},
	},
	"bed-sheets": {
		options: map[string]rule{
			"size":  {required: true, valid: anySize},
			"color": {required: true, valid: wordKey},
		},
		specs: map[string]rule{
			"material":     {valid: oneOf("cotton", "satin", "microfiber")},
			"thread_count": {valid: intBetween(50, 2000)},
			"pieces":       {valid: intBetween(1, 20)},
		},
	},
	"pillows": {
		options: map[string]rule{
			"size":     {required: true, valid: anySize},
			"firmness": {required: true, valid: firmness},
		},
		specs: map[string]rule{
			"filling": {valid: oneOf("fiber", "memory_foam", "feather", "latex")},
		},
	},
	"duvets-blankets": {
		options: map[string]rule{
			"size":  {required: true, valid: anySize},
			"color": {required: true, valid: wordKey},
		},
		specs: map[string]rule{
			"material":   {valid: wordKey},
			"weight_gsm": {valid: intBetween(50, 1000)},
			"season":     {valid: oneOf("summer", "winter", "all_season")},
		},
	},
	"mattress-protectors": {
		options: map[string]rule{
			"size": {required: true, valid: mattressSizes},
		},
		specs: map[string]rule{
			"material":   {valid: wordKey},
			"waterproof": {valid: isBool},
		},
	},
}

// attributeProblem says which key is wrong and why.
type attributeProblem struct {
	Field   string
	Message string
}

// checkSpecs returns what is wrong with a product's specs; nothing means valid.
func checkSpecs(categorySlug string, specs JSONMap) []attributeProblem {
	return check("specs", categoryRules[categorySlug].specs, specs)
}

// checkOptions does the same for one variant. A category without rules allows no keys.
func checkOptions(categorySlug string, options JSONMap) []attributeProblem {
	return check("options", categoryRules[categorySlug].options, options)
}

func check(prefix string, rules map[string]rule, values JSONMap) []attributeProblem {
	var problems []attributeProblem
	add := func(key, message string) {
		problems = append(problems, attributeProblem{Field: prefix + "." + key, Message: message})
	}
	for key, value := range values {
		switch r, known := rules[key]; {
		case !known:
			add(key, "is not allowed for this category")
		case !r.valid(value):
			add(key, "is not an allowed value")
		}
	}
	for key, r := range rules {
		if _, present := values[key]; r.required && !present {
			add(key, "is required")
		}
	}
	// Maps have no order; sort so the same input gives the same answer.
	sort.Slice(problems, func(i, j int) bool { return problems[i].Field < problems[j].Field })
	return problems
}

func oneOf(allowed ...string) func(any) bool {
	return func(value any) bool {
		text, ok := value.(string)
		return ok && slices.Contains(allowed, text)
	}
}

func matches(pattern string) func(any) bool {
	expression := regexp.MustCompile(pattern)
	return func(value any) bool {
		text, ok := value.(string)
		return ok && expression.MatchString(text)
	}
}

// intBetween accepts a whole number. Decoded JSON numbers arrive as float64.
func intBetween(low, high float64) func(any) bool {
	return func(value any) bool {
		number, ok := value.(float64)
		return ok && number == math.Trunc(number) && number >= low && number <= high
	}
}

// listOf accepts a list with at least one item, all valid and none repeated.
func listOf(item func(any) bool) func(any) bool {
	return func(value any) bool {
		list, ok := value.([]any)
		if !ok || len(list) == 0 {
			return false
		}
		seen := map[any]bool{}
		for _, element := range list {
			// item runs first: it rejects non-strings, which could not be map keys.
			if !item(element) || seen[element] {
				return false
			}
			seen[element] = true
		}
		return true
	}
}

func isBool(value any) bool {
	_, ok := value.(bool)
	return ok
}
