# bidscript

`bidscript` is a tiny DSL for rule-based bid adjustments. A script evaluates a small set of advertising metrics and produces a single result like `+0.05%`, `-0.02`, or `=1.25`.

## Package layout

- `bidscript` -- public entry point. Exposes `Program`, `Run`, metric kinds, and the result types.
- `token` -- token definitions, keyword lookup, and whether each metric is integer- or decimal-valued.
- `lexer` -- turns source text into tokens.
- `ast` -- small AST for terminal actions, metric conditions, intervals, and literals.
- `parser` -- handwritten parser for the DSL, plus parse-time validation and parse errors.
- `evaluator` -- walks the AST against a `Metrics` input and returns the final bid action.
- `examples` -- one example program using nested conditions.

## Language Grammar

```
<program> ::= <node>

<node> ::= <terminal> | <condition>

<terminal> ::= <shift> | <set>
<shift> ::= <op> <decimal> %?
<set> ::= = <decimal>
<op> ::= + | -

<condition> ::= <metric> <branch>+ <default>?
<default> ::= default <branch>
<branch> ::= <interval> ( <node> )

<interval> ::= [ <interval_value> , <interval_value> ]
<interval_value> ::= <natural> | <decimal> | _

<metric> ::= impressions
           | clicks
           | sales
           | orders
           | cpc
           | ctr
           | acos
           | roas

<natural> ::= 0 | <nonzero_digit> <digit>*
<decimal> ::= <natural> . <digit>*

<digit> ::= 0 | <nonzero_digit>
<nonzero_digit> ::= 1 | 2 | 3 | 4 | 5 | 6 | 7 | 8 | 9
```

## Parser

The parser is a simple recursive descent parser with one-token lookahead. That works well here because the language is intentionally tiny: a program is just one statement, statements are either terminal actions or metric-based branches, and expressions are limited to metric references and numeric literals.

Because the grammar is so constrained, we can also do most of the semantic checking while parsing. For example, the parser already validates interval bounds and makes sure interval values match the metric type they are compared against. For this use-case, that means we do not need a separate semantic-analysis pass.

If this DSL grew much beyond its current shape, this parser would start to show its limits. Adding richer expressions, precedence rules, identifiers, or more advanced control flow would likely justify a more capable parser design such as a Pratt parser, along with a clearer separation between parsing and later semantic analysis.

## Limitations

- The interpreter is deliberately simple because the DSL is deliberately constrained.
- There are no identifiers or local variables. The only named values are the fixed global metrics supplied to `Run()`, so there is no symbol table.
- There are no arithmetic or logical expressions inside the language.
- There are no data structures or similarly rich language features.
- Some derived metrics can be undefined. For example, ACoS is a ratio, so it can be undefined on divide-by-zero inputs. A practical workaround is to pass `-1` for that metric value before evaluation. Since negative numeric literals are not part of the grammar, that value can only fall through to the `default` branch rather than matching a normal interval.
