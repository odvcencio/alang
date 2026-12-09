package alang

import (
	"github.com/odvcencio/gotreesitter/grammargen"
)

// Precedence levels matching lang/parser.go and SPEC.md §3.5:
//
//	0:  spawn (right)
//	1:  |> (left)
//	2:  lambda, ternary (right)
//	3:  or (left)
//	4:  and (left)
//	5:  not (prefix)
//	6:  comparisons (chained)
//	7:  | (left)
//	8:  + - (left)
//	9:  * / // % (left)
//	10: unary + -, await (prefix)
//	11: ** (right)
//	12: call, subscript, attribute (left)
const (
	precSpawn       = 0
	precPipe        = 1
	precConditional = 2
	precOr          = 3
	precAnd         = 4
	precNot         = 5
	precCompare     = 6
	precBitOr       = 7
	precPlus        = 8
	precTimes       = 9
	precUnary       = 10
	precPower       = 11
	precCall        = 12
)

// AlangGrammar builds the pure-Go grammargen IR for alang.
func AlangGrammar() *grammargen.Grammar {
	g := grammargen.NewGrammar("alang")
	g.TableBuilder = grammargen.TableBuilderTreeSitter

	g.SetWord("identifier")

	g.SetExtras(
		grammargen.Sym("comment"),
		grammargen.Pat(`[\s\f\uFEFF\u2060\u200B]|\r?\n`),
		grammargen.Sym("line_continuation"),
	)

	g.SetConflicts([]string{"_atom_no_parens", "target_list"})

	g.SetExternals(
		grammargen.Sym("_newline"),
		grammargen.Sym("_indent"),
		grammargen.Sym("_dedent"),
		grammargen.Sym("string_start"),
		grammargen.Sym("_string_content"),
		grammargen.Sym("escape_interpolation"),
		grammargen.Sym("string_end"),
		// Tracked for lookahead context in scanner.go (never emitted).
		grammargen.Str("]"),
		grammargen.Str(")"),
		grammargen.Str("}"),
		grammargen.Str("except"),
	)

	g.SetInline(
		"_statement",
		"_simple_statement",
		"_small_statement",
		"_compound_statement",
		"_identifier",
	)

	// ---- Program & statements ----

	g.Define("program", grammargen.Repeat(grammargen.Sym("_statement")))

	g.Define("_statement", grammargen.Choice(
		grammargen.Sym("_simple_statement"),
		grammargen.Sym("_compound_statement"),
	))

	g.Define("_simple_statement", grammargen.Seq(
		grammargen.Sym("_small_statement"),
		grammargen.Sym("_newline"),
	))

	g.Define("_small_statement", grammargen.Choice(
		grammargen.Sym("assignment"),
		grammargen.Sym("return_statement"),
		grammargen.Sym("pass_statement"),
		grammargen.Sym("expression_statement"),
	))

	g.Define("assignment", grammargen.Seq(
		grammargen.Field("left", grammargen.Sym("target_list")),
		grammargen.Str("="),
		grammargen.Field("right", grammargen.Sym("_expression_or_list")),
	))

	g.Define("target_list", grammargen.CommaSep1(grammargen.Sym("_identifier")))

	g.Define("return_statement", grammargen.Seq(
		grammargen.Str("return"),
		grammargen.Optional(grammargen.Sym("_expression_or_list")),
	))

	g.Define("pass_statement", grammargen.Str("pass"))

	g.Define("expression_statement", grammargen.Sym("_expression_or_list"))

	g.Define("_expression_or_list", grammargen.Choice(
		grammargen.Sym("_expression"),
		grammargen.Sym("expression_list"),
	))

	g.Define("expression_list", grammargen.Seq(
		grammargen.Sym("_expression"),
		grammargen.Str(","),
		grammargen.Optional(grammargen.Seq(
			grammargen.CommaSep1(grammargen.Sym("_expression")),
			grammargen.Optional(grammargen.Str(",")),
		)),
	))

	g.Define("_compound_statement", grammargen.Choice(
		grammargen.Sym("decorated_definition"),
		grammargen.Sym("function_definition"),
		grammargen.Sym("if_statement"),
		grammargen.Sym("for_statement"),
		grammargen.Sym("try_statement"),
	))

	g.Define("decorated_definition", grammargen.Seq(
		grammargen.Repeat1(grammargen.Sym("decorator")),
		grammargen.Field("definition", grammargen.Sym("function_definition")),
	))

	g.Define("decorator", grammargen.Seq(
		grammargen.Str("@"),
		grammargen.Sym("_expression"),
		grammargen.Sym("_newline"),
	))

	g.Define("function_definition", grammargen.Seq(
		grammargen.Str("def"),
		grammargen.Field("name", grammargen.Sym("_identifier")),
		grammargen.Field("parameters", grammargen.Sym("parameters")),
		grammargen.Optional(grammargen.Seq(
			grammargen.Str("->"),
			grammargen.Field("return_type", grammargen.Sym("type_annotation")),
		)),
		grammargen.Str(":"),
		grammargen.Field("body", grammargen.Sym("block")),
	))

	g.Define("parameters", grammargen.Seq(
		grammargen.Str("("),
		grammargen.Optional(commaSepTrailing(grammargen.Sym("parameter"))),
		grammargen.Str(")"),
	))

	g.Define("parameter", grammargen.Choice(
		grammargen.Seq(grammargen.Str("*"), grammargen.Field("name", grammargen.Sym("_identifier"))),
		grammargen.Seq(
			grammargen.Field("name", grammargen.Sym("_identifier")),
			grammargen.Optional(grammargen.Seq(
				grammargen.Str(":"),
				grammargen.Field("type", grammargen.Sym("type_annotation")),
			)),
			grammargen.Optional(grammargen.Seq(
				grammargen.Str("="),
				grammargen.Field("default", grammargen.Sym("_ternary_expression")),
			)),
		),
	))

	g.Define("type_annotation", grammargen.Choice(
		grammargen.Sym("string"),
		grammargen.Seq(
			grammargen.Sym("_identifier"),
			grammargen.Optional(grammargen.Sym("type_arguments")),
			grammargen.Optional(grammargen.Seq(
				grammargen.Str("|"),
				grammargen.Choice(grammargen.Sym("none"), grammargen.Sym("type_annotation")),
			)),
		),
	))

	g.Define("type_arguments", grammargen.Seq(
		grammargen.Str("["),
		grammargen.Optional(commaSepTrailing(grammargen.Choice(
			grammargen.Sym("type_annotation"),
			grammargen.Sym("none"),
		))),
		grammargen.Str("]"),
	))

	g.Define("block", grammargen.Choice(
		grammargen.Sym("_simple_statement"),
		grammargen.Seq(
			grammargen.Sym("_newline"),
			grammargen.Sym("_indent"),
			grammargen.Repeat1(grammargen.Sym("_statement")),
			grammargen.Sym("_dedent"),
		),
	))

	g.Define("if_statement", grammargen.Seq(
		grammargen.Str("if"),
		grammargen.Field("condition", grammargen.Sym("_expression")),
		grammargen.Str(":"),
		grammargen.Field("consequence", grammargen.Sym("block")),
		grammargen.Repeat(grammargen.Sym("elif_clause")),
		grammargen.Optional(grammargen.Sym("else_clause")),
	))

	g.Define("elif_clause", grammargen.Seq(
		grammargen.Str("elif"),
		grammargen.Field("condition", grammargen.Sym("_expression")),
		grammargen.Str(":"),
		grammargen.Field("consequence", grammargen.Sym("block")),
	))

	g.Define("else_clause", grammargen.Seq(
		grammargen.Str("else"),
		grammargen.Str(":"),
		grammargen.Field("body", grammargen.Sym("block")),
	))

	g.Define("for_statement", grammargen.Seq(
		grammargen.Str("for"),
		grammargen.Field("left", grammargen.Sym("target_list")),
		grammargen.Str("in"),
		grammargen.Field("right", grammargen.Sym("_expression")),
		grammargen.Str(":"),
		grammargen.Field("body", grammargen.Sym("block")),
	))

	g.Define("try_statement", grammargen.Seq(
		grammargen.Str("try"),
		grammargen.Str(":"),
		grammargen.Field("body", grammargen.Sym("block")),
		grammargen.Sym("except_clause"),
	))

	g.Define("except_clause", grammargen.Seq(
		grammargen.Str("except"),
		grammargen.Optional(grammargen.Field("name", grammargen.Sym("_identifier"))),
		grammargen.Str(":"),
		grammargen.Field("body", grammargen.Sym("block")),
	))

	// ---- Expressions ----

	g.Define("_expression", grammargen.Choice(
		grammargen.Sym("pipe_expression"),
		grammargen.Sym("_ternary_expression"),
	))

	g.Define("pipe_expression", grammargen.PrecLeft(precPipe, grammargen.Seq(
		grammargen.Field("left", grammargen.Sym("_expression")),
		grammargen.Str("|>"),
		grammargen.Field("right", grammargen.Sym("_ternary_expression")),
	)))

	g.Define("_ternary_expression", grammargen.Choice(
		grammargen.Sym("lambda"),
		grammargen.Sym("conditional_expression"),
		grammargen.Sym("_or_expression"),
	))

	g.Define("conditional_expression", grammargen.PrecRight(precConditional, grammargen.Seq(
		grammargen.Field("consequence", grammargen.Sym("_or_expression")),
		grammargen.Str("if"),
		grammargen.Field("condition", grammargen.Sym("_or_expression")),
		grammargen.Str("else"),
		grammargen.Field("alternative", grammargen.Sym("_ternary_expression")),
	)))

	g.Define("lambda", grammargen.PrecRight(precConditional, grammargen.Seq(
		grammargen.Str("lambda"),
		grammargen.Optional(grammargen.Field("parameters", grammargen.Sym("lambda_parameters"))),
		grammargen.Str(":"),
		grammargen.Field("body", grammargen.Sym("_ternary_expression")),
	)))

	g.Define("lambda_parameters", commaSepTrailing(grammargen.Sym("lambda_parameter")))

	g.Define("lambda_parameter", grammargen.Choice(
		grammargen.Seq(grammargen.Str("*"), grammargen.Field("name", grammargen.Sym("_identifier"))),
		grammargen.Seq(
			grammargen.Field("name", grammargen.Sym("_identifier")),
			grammargen.Optional(grammargen.Seq(
				grammargen.Str("="),
				grammargen.Field("default", grammargen.Sym("_ternary_expression")),
			)),
		),
	))

	g.Define("_or_expression", grammargen.Choice(
		grammargen.Alias(grammargen.Sym("or_operator"), "boolean_operator", true),
		grammargen.Sym("_and_expression"),
	))

	g.Define("or_operator", grammargen.PrecLeft(precOr, grammargen.Seq(
		grammargen.Field("left", grammargen.Sym("_or_expression")),
		grammargen.Field("operator", grammargen.Str("or")),
		grammargen.Field("right", grammargen.Sym("_and_expression")),
	)))

	g.Define("_and_expression", grammargen.Choice(
		grammargen.Alias(grammargen.Sym("and_operator"), "boolean_operator", true),
		grammargen.Sym("_not_expression"),
	))

	g.Define("and_operator", grammargen.PrecLeft(precAnd, grammargen.Seq(
		grammargen.Field("left", grammargen.Sym("_and_expression")),
		grammargen.Field("operator", grammargen.Str("and")),
		grammargen.Field("right", grammargen.Sym("_not_expression")),
	)))

	g.Define("_not_expression", grammargen.Choice(
		grammargen.Sym("not_operator"),
		grammargen.Sym("_comparison_expression"),
	))

	g.Define("not_operator", grammargen.Prec(precNot, grammargen.Seq(
		grammargen.Str("not"),
		grammargen.Field("argument", grammargen.Sym("_not_expression")),
	)))

	g.Define("_comparison_expression", grammargen.Choice(
		grammargen.Sym("comparison_operator"),
		grammargen.Sym("_bitor_expression"),
	))

	g.Define("comparison_operator", grammargen.PrecLeft(precCompare, grammargen.Seq(
		grammargen.Sym("_bitor_expression"),
		grammargen.Repeat1(grammargen.Seq(
			grammargen.Field("operators", grammargen.Choice(
				grammargen.Str("=="),
				grammargen.Str("!="),
				grammargen.Str("<"),
				grammargen.Str("<="),
				grammargen.Str(">"),
				grammargen.Str(">="),
				grammargen.Str("in"),
				grammargen.Alias(grammargen.Seq(grammargen.Str("not"), grammargen.Str("in")), "not in", false),
				grammargen.Str("is"),
				grammargen.Alias(grammargen.Seq(grammargen.Str("is"), grammargen.Str("not")), "is not", false),
			)),
			grammargen.Sym("_bitor_expression"),
		)),
	)))

	g.Define("_bitor_expression", grammargen.Choice(
		grammargen.Alias(grammargen.Sym("bitor_operator"), "binary_operator", true),
		grammargen.Sym("_additive_expression"),
	))

	g.Define("bitor_operator", grammargen.PrecLeft(precBitOr, grammargen.Seq(
		grammargen.Field("left", grammargen.Sym("_bitor_expression")),
		grammargen.Field("operator", grammargen.Str("|")),
		grammargen.Field("right", grammargen.Sym("_additive_expression")),
	)))

	g.Define("_additive_expression", grammargen.Choice(
		grammargen.Alias(grammargen.Sym("additive_operator"), "binary_operator", true),
		grammargen.Sym("_multiplicative_expression"),
	))

	g.Define("additive_operator", grammargen.PrecLeft(precPlus, grammargen.Seq(
		grammargen.Field("left", grammargen.Sym("_additive_expression")),
		grammargen.Field("operator", grammargen.Choice(grammargen.Str("+"), grammargen.Str("-"))),
		grammargen.Field("right", grammargen.Sym("_multiplicative_expression")),
	)))

	g.Define("_multiplicative_expression", grammargen.Choice(
		grammargen.Alias(grammargen.Sym("multiplicative_operator"), "binary_operator", true),
		grammargen.Sym("_unary_expression"),
	))

	g.Define("multiplicative_operator", grammargen.PrecLeft(precTimes, grammargen.Seq(
		grammargen.Field("left", grammargen.Sym("_multiplicative_expression")),
		grammargen.Field("operator", grammargen.Choice(
			grammargen.Str("*"),
			grammargen.Str("/"),
			grammargen.Str("//"),
			grammargen.Str("%"),
		)),
		grammargen.Field("right", grammargen.Sym("_unary_expression")),
	)))

	g.Define("_unary_expression", grammargen.Choice(
		grammargen.Sym("unary_operator"),
		grammargen.Sym("spawn_expression"),
		grammargen.Sym("await_expression"),
		grammargen.Sym("_power_expression"),
	))

	g.Define("unary_operator", grammargen.Prec(precUnary, grammargen.Seq(
		grammargen.Field("operator", grammargen.Choice(grammargen.Str("-"), grammargen.Str("+"))),
		grammargen.Field("argument", grammargen.Sym("_unary_expression")),
	)))

	g.Define("spawn_expression", grammargen.PrecRight(precSpawn, grammargen.Seq(
		grammargen.Str("spawn"),
		grammargen.Field("expression", grammargen.Sym("_expression")),
	)))

	// Soft-keyword `await`: prefix operator when followed by an operand start
	// (excluding `(`), otherwise parsed as identifier/call (`await(x, timeout=5)`).
	g.Define("await_expression", grammargen.PrecDynamic(2, grammargen.Prec(precUnary, grammargen.Seq(
		grammargen.Str("await"),
		grammargen.Field("argument", grammargen.Sym("_await_operand")),
	))))

	g.Define("_await_operand", grammargen.Choice(
		grammargen.Sym("spawn_expression"),
		grammargen.Sym("await_expression"),
		grammargen.Sym("_power_no_parens"),
	))

	g.Define("_power_no_parens", grammargen.Choice(
		grammargen.Alias(grammargen.Sym("_power_op_no_parens"), "binary_operator", true),
		grammargen.Sym("_postfix_no_parens"),
	))

	g.Define("_power_op_no_parens", grammargen.PrecRight(precPower, grammargen.Seq(
		grammargen.Field("left", grammargen.Sym("_postfix_no_parens")),
		grammargen.Field("operator", grammargen.Str("**")),
		grammargen.Field("right", grammargen.Sym("_unary_expression")),
	)))

	g.Define("_postfix_no_parens", grammargen.Choice(
		grammargen.Alias(grammargen.Sym("_call_no_parens"), "call", true),
		grammargen.Alias(grammargen.Sym("_subscript_no_parens"), "subscript", true),
		grammargen.Alias(grammargen.Sym("_attribute_no_parens"), "attribute", true),
		grammargen.Sym("_atom_no_parens"),
	))

	g.Define("_call_no_parens", grammargen.PrecLeft(precCall, grammargen.Seq(
		grammargen.Field("function", grammargen.Sym("_postfix_no_parens")),
		grammargen.Field("arguments", grammargen.Sym("argument_list")),
	)))

	g.Define("_subscript_no_parens", grammargen.PrecLeft(precCall, grammargen.Seq(
		grammargen.Field("value", grammargen.Sym("_postfix_no_parens")),
		grammargen.Str("["),
		grammargen.Field("subscript", grammargen.Choice(grammargen.Sym("_expression"), grammargen.Sym("slice"))),
		grammargen.Str("]"),
	)))

	g.Define("_attribute_no_parens", grammargen.PrecLeft(precCall, grammargen.Seq(
		grammargen.Field("object", grammargen.Sym("_postfix_no_parens")),
		grammargen.Str("."),
		grammargen.Field("attribute", grammargen.Sym("_identifier")),
	)))

	g.Define("_power_expression", grammargen.Choice(
		grammargen.Alias(grammargen.Sym("power_operator"), "binary_operator", true),
		grammargen.Sym("_postfix_expression"),
	))

	g.Define("power_operator", grammargen.PrecRight(precPower, grammargen.Seq(
		grammargen.Field("left", grammargen.Sym("_postfix_expression")),
		grammargen.Field("operator", grammargen.Str("**")),
		grammargen.Field("right", grammargen.Sym("_unary_expression")),
	)))

	g.Define("_postfix_expression", grammargen.Choice(
		grammargen.Sym("call"),
		grammargen.Sym("subscript"),
		grammargen.Sym("attribute"),
		grammargen.Sym("_primary_expression"),
	))

	g.Define("call", grammargen.PrecLeft(precCall, grammargen.Seq(
		grammargen.Field("function", grammargen.Sym("_postfix_expression")),
		grammargen.Field("arguments", grammargen.Sym("argument_list")),
	)))

	g.Define("subscript", grammargen.PrecLeft(precCall, grammargen.Seq(
		grammargen.Field("value", grammargen.Sym("_postfix_expression")),
		grammargen.Str("["),
		grammargen.Field("subscript", grammargen.Choice(grammargen.Sym("_expression"), grammargen.Sym("slice"))),
		grammargen.Str("]"),
	)))

	g.Define("slice", grammargen.Seq(
		grammargen.Optional(grammargen.Sym("_expression")),
		grammargen.Str(":"),
		grammargen.Optional(grammargen.Sym("_expression")),
		grammargen.Optional(grammargen.Seq(
			grammargen.Str(":"),
			grammargen.Optional(grammargen.Sym("_expression")),
		)),
	))

	g.Define("attribute", grammargen.PrecLeft(precCall, grammargen.Seq(
		grammargen.Field("object", grammargen.Sym("_postfix_expression")),
		grammargen.Str("."),
		grammargen.Field("attribute", grammargen.Sym("_identifier")),
	)))

	g.Define("argument_list", grammargen.Seq(
		grammargen.Str("("),
		grammargen.Optional(grammargen.Choice(
			commaSepTrailing(grammargen.Sym("_argument")),
			grammargen.Sym("generator_expression"),
		)),
		grammargen.Str(")"),
	))

	g.Define("_argument", grammargen.Choice(
		grammargen.Sym("_expression"),
		grammargen.Sym("list_splat"),
		grammargen.Sym("keyword_argument"),
	))

	g.Define("list_splat", grammargen.Seq(grammargen.Str("*"), grammargen.Sym("_expression")))

	g.Define("keyword_argument", grammargen.Seq(
		grammargen.Field("name", grammargen.Sym("_identifier")),
		grammargen.Str("="),
		grammargen.Field("value", grammargen.Sym("_expression")),
	))

	g.Define("generator_expression", grammargen.Seq(
		grammargen.Field("body", grammargen.Sym("_expression")),
		grammargen.Sym("for_in_clause"),
		grammargen.Repeat(grammargen.Sym("if_clause")),
	))

	g.Define("_primary_expression", grammargen.Choice(
		grammargen.Sym("_atom_no_parens"),
		grammargen.Sym("parenthesized_expression"),
	))

	g.Define("_atom_no_parens", grammargen.Choice(
		grammargen.Sym("_identifier"),
		grammargen.Sym("integer"),
		grammargen.Sym("float"),
		grammargen.Sym("string"),
		grammargen.Sym("concatenated_string"),
		grammargen.Sym("true"),
		grammargen.Sym("false"),
		grammargen.Sym("none"),
		grammargen.Sym("list"),
		grammargen.Sym("list_comprehension"),
		grammargen.Sym("dict"),
		grammargen.Sym("dictionary_comprehension"),
	))

	g.Define("parenthesized_expression", grammargen.Seq(
		grammargen.Str("("),
		grammargen.Sym("_expression"),
		grammargen.Str(")"),
	))

	g.Define("list", grammargen.Seq(
		grammargen.Str("["),
		grammargen.Optional(commaSepTrailing(grammargen.Choice(
			grammargen.Sym("_expression"),
			grammargen.Sym("list_splat"),
		))),
		grammargen.Str("]"),
	))

	g.Define("list_comprehension", grammargen.Seq(
		grammargen.Str("["),
		grammargen.Field("body", grammargen.Sym("_expression")),
		grammargen.Sym("for_in_clause"),
		grammargen.Repeat(grammargen.Sym("if_clause")),
		grammargen.Str("]"),
	))

	g.Define("dict", grammargen.Seq(
		grammargen.Str("{"),
		grammargen.Optional(commaSepTrailing(grammargen.Choice(
			grammargen.Sym("pair"),
			grammargen.Sym("dictionary_splat"),
		))),
		grammargen.Str("}"),
	))

	g.Define("dictionary_comprehension", grammargen.Seq(
		grammargen.Str("{"),
		grammargen.Field("key", grammargen.Sym("_expression")),
		grammargen.Str(":"),
		grammargen.Field("value", grammargen.Sym("_expression")),
		grammargen.Sym("for_in_clause"),
		grammargen.Repeat(grammargen.Sym("if_clause")),
		grammargen.Str("}"),
	))

	g.Define("pair", grammargen.Seq(
		grammargen.Field("key", grammargen.Sym("_expression")),
		grammargen.Str(":"),
		grammargen.Field("value", grammargen.Sym("_expression")),
	))

	g.Define("dictionary_splat", grammargen.Seq(grammargen.Str("**"), grammargen.Sym("_expression")))

	g.Define("for_in_clause", grammargen.Seq(
		grammargen.Str("for"),
		grammargen.Field("left", grammargen.Sym("target_list")),
		grammargen.Str("in"),
		grammargen.Field("right", grammargen.Sym("_or_expression")),
	))

	g.Define("if_clause", grammargen.Seq(
		grammargen.Str("if"),
		grammargen.Sym("_or_expression"),
	))

	// ---- Strings & f-string templates ----

	g.Define("concatenated_string", grammargen.PrecRight(0, grammargen.Seq(
		grammargen.Sym("string"),
		grammargen.Repeat1(grammargen.Sym("string")),
	)))

	g.Define("string", grammargen.Seq(
		grammargen.Sym("string_start"),
		grammargen.Repeat(grammargen.Sym("_fstring_part")),
		grammargen.Sym("string_end"),
	))

	g.Define("_fstring_part", grammargen.Choice(
		grammargen.Sym("interpolation"),
		grammargen.Sym("template_for"),
		grammargen.Sym("template_if"),
		grammargen.Sym("string_content"),
		grammargen.Sym("escape_sequence"),
		grammargen.Sym("escape_interpolation"),
	))

	g.Define("string_content", grammargen.PrecLeft(0, grammargen.Repeat1(grammargen.Sym("_string_content"))))

	g.Define("escape_sequence", grammargen.Token(grammargen.Prec(1, grammargen.Seq(
		grammargen.Str(`\`),
		grammargen.Choice(grammargen.Pat(`\r?\n`), grammargen.Pat(`.`)),
	))))

	g.Define("interpolation", grammargen.Seq(
		grammargen.Str("{"),
		grammargen.Field("expression", grammargen.Sym("_expression")),
		grammargen.Optional(grammargen.Field("conversion", grammargen.Sym("type_conversion"))),
		grammargen.Str("}"),
	))

	g.Define("type_conversion", grammargen.Str("!r"))

	g.Define("template_for", grammargen.Seq(
		grammargen.Alias(grammargen.Sym("_template_for_start"), "{for", false),
		grammargen.Field("left", grammargen.Sym("target_list")),
		grammargen.Str("in"),
		grammargen.Field("right", grammargen.Sym("_expression")),
		grammargen.Str("}"),
		grammargen.Repeat(grammargen.Sym("_fstring_part")),
		grammargen.Sym("template_end"),
	))

	g.Define("template_if", grammargen.Seq(
		grammargen.Alias(grammargen.Sym("_template_if_start"), "{if", false),
		grammargen.Field("condition", grammargen.Sym("_expression")),
		grammargen.Str("}"),
		grammargen.Repeat(grammargen.Sym("_fstring_part")),
		grammargen.Repeat(grammargen.Sym("template_elif")),
		grammargen.Optional(grammargen.Sym("template_else")),
		grammargen.Sym("template_end"),
	))

	g.Define("template_elif", grammargen.Seq(
		grammargen.Alias(grammargen.Sym("_template_elif_start"), "{elif", false),
		grammargen.Field("condition", grammargen.Sym("_expression")),
		grammargen.Str("}"),
		grammargen.Repeat(grammargen.Sym("_fstring_part")),
	))

	g.Define("template_else", grammargen.Seq(
		grammargen.Alias(grammargen.Sym("_template_else_tag"), "{else}", false),
		grammargen.Repeat(grammargen.Sym("_fstring_part")),
	))

	g.Define("template_end", grammargen.Token(grammargen.Seq(
		grammargen.Str("{"),
		grammargen.Pat(`[ \t\r\n]*`),
		grammargen.Str("end"),
		grammargen.Pat(`[ \t\r\n]*`),
		grammargen.Str("}"),
	)))

	g.Define("_template_for_start", grammargen.Token(grammargen.Seq(
		grammargen.Str("{"),
		grammargen.Pat(`[ \t\r\n]*`),
		grammargen.Str("for"),
		grammargen.Pat(`[ \t\r\n]+`),
	)))

	g.Define("_template_if_start", grammargen.Token(grammargen.Seq(
		grammargen.Str("{"),
		grammargen.Pat(`[ \t\r\n]*`),
		grammargen.Str("if"),
		grammargen.Pat(`[ \t\r\n]+`),
	)))

	g.Define("_template_elif_start", grammargen.Token(grammargen.Seq(
		grammargen.Str("{"),
		grammargen.Pat(`[ \t\r\n]*`),
		grammargen.Str("elif"),
		grammargen.Pat(`[ \t\r\n]+`),
	)))

	g.Define("_template_else_tag", grammargen.Token(grammargen.Seq(
		grammargen.Str("{"),
		grammargen.Pat(`[ \t\r\n]*`),
		grammargen.Str("else"),
		grammargen.Pat(`[ \t\r\n]*`),
		grammargen.Str("}"),
	)))

	// ---- Terminals ----

	g.Define("_identifier", grammargen.Choice(
		grammargen.Sym("identifier"),
		grammargen.Alias(grammargen.Str("await"), "identifier", true),
	))

	g.Define("identifier", grammargen.Pat(`[_\p{L}][_\p{L}\p{Nd}]*`))
	g.Define("true", grammargen.Str("True"))
	g.Define("false", grammargen.Str("False"))
	g.Define("none", grammargen.Str("None"))

	g.Define("integer", grammargen.Token(grammargen.Pat(`[0-9][0-9_]*`)))

	g.Define("float", grammargen.Token(grammargen.Choice(
		grammargen.Pat(`[0-9][0-9_]*\.[0-9][0-9_]*(?:[eE][+-]?[0-9][0-9_]*)?`),
		grammargen.Pat(`\.[0-9][0-9_]*(?:[eE][+-]?[0-9][0-9_]*)?`),
		grammargen.Pat(`[0-9][0-9_]*[eE][+-]?[0-9][0-9_]*`),
	)))

	g.Define("comment", grammargen.Token(grammargen.Seq(
		grammargen.Str("#"),
		grammargen.Pat(`[^\r\n]*`),
	)))

	g.Define("line_continuation", grammargen.Token(grammargen.Seq(
		grammargen.Str(`\`),
		grammargen.Optional(grammargen.Str("\r")),
		grammargen.Str("\n"),
	)))

	return g
}

func commaSepTrailing(rule *grammargen.Rule) *grammargen.Rule {
	return grammargen.Seq(
		rule,
		grammargen.Repeat(grammargen.Seq(grammargen.Str(","), rule)),
		grammargen.Optional(grammargen.Str(",")),
	)
}
