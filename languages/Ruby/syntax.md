---
title: Ruby Syntax
type: language
status: draft
confidence: medium
sources:
  - https://docs.ruby-lang.org/en/master/
  - https://www.ruby-lang.org/en/documentation/quickstart/
  - https://guides.rubyonrails.org/
tags: [languages, ruby, syntax]
created: 2026-12-23
updated: 2026-12-23
---

# Ruby syntax

Ruby is a dynamically typed, interpreted, object-oriented language where everything is an object and blocks are everywhere. Its syntax is designed for readability and expressiveness — significant indentation-style blocks closed with `end`, implicit returns, method-call parentheses that are optional, and metaprogramming hooks that make Rails' DSLs possible.

## Brief history

- **1993–95** — Yukihiro "Matz" Matsumoto designs Ruby, blending Perl (text processing, regex), Smalltalk (pure OOP), and Python (readability). Ruby 0.95 released in 1995.
- **1999–2004** — Ruby gains popularity in Japan; the Pragmatic Programmer book (2000) spreads it; Rails appears in 2004 (DHH, extracted from Basecamp) and makes Ruby famous.
- **2007–2010** — Rails 2/3, Bundler, RSpec; Ruby 1.9 (2007) brings a new VM (YARV), fibers, new hash syntax. Ruby 1.9.3/2.0 (2013) add keyword args, symbol arrays, `%i`.
- **2014–2019** — Ruby 2.x: refinements, safe navigation `&.`, `frozen_string_literal`, `it`? later. Rails 5/6, Action Cable, Hotwire era begins.
- **2020** — Ruby 3.0: performance goal 3× faster, Ractors (parallel actors), Fiber Scheduler, type signatures (`RBS`).
- **2022–2024** — Ruby 3.1/3.2: YJIT in production, better debugger; 3.3 (2023) introduces Prism parser; Rails 7/8 (2024/2025) add Solid Queue/Cache/Cable, built-in auth, Kamal deploys.
- **Today** — annual December releases; Prism parser, YJIT ongoing, Ruby 3.4/3.5; Ruby remains primary for Rails web development.

## Feature overview

What Ruby hands you, grouped. Each item is shown syntactically in the sections below.

**Values and types**
- Everything is an object: `Integer`, `Float`, `String`, `Symbol`, `Array`, `Hash`, `Range`, `Regexp`, `nil`
- Truthiness: only `nil` and `false` are falsy — `0`, `""`, `[]` are truthy
- Symbols (`:name`) as lightweight interned identifiers
- Dynamic typing; optional RBS/Sorbet signatures; `frozen_string_literal` comments

**Functions and blocks**
- Methods with optional parentheses, default args, keyword args, splat `*args`/`**kwargs`
- Blocks `{ ... }` / `do ... end` with `yield`, `Proc`, lambdas `->`
- Implicit returns — the last expression in a method is returned
- Modules for mixins (`include`/`extend`/`prepend`) and namespaces

**Object model**
- Classes with single inheritance, modules for multiple mixins
- `attr_reader`/`attr_writer`/`attr_accessor`, `initialize`, `to_s`/`inspect`
- Metaprogramming: `define_method`, `method_missing`, `send`, `respond_to?`, open classes
- Exceptions (`begin`/`rescue`/`ensure`/`raise`); pattern matching (`case ... in`, 3.0+)

**Tooling**
- RubyGems + Bundler, Rake, IRB/Pry, RSpec/Minitest, RuboCop, YJIT
- Rails: ActiveRecord, ActionController, migrations, ActiveJob, Hotwire

**Deliberately missing**
- No static typing enforced by the engine (optional Sorbet/RBS), no compile step
- No interfaces/keyword `implements` (modules + duck typing instead), no method overloading by signature
- No true parallel CPU threads in MRI (GVL; Ractors/processes instead), no operator overloading? Ruby does allow operator methods
- No `defer` (use `ensure` with blocks/`File.open`); no tail-call optimization by default

## Outline

- Files and gems
- Variables, symbols, strings
- Hashes and arrays
- Control flow and pattern matching
- Methods, blocks, procs, lambdas
- Classes, modules, mixins
- Exceptions and `ensure`
- Unique-syntax cheat sheet
- Pitfalls

## Files and gems

```ruby
# Gemfile -> bundle install; require 'gem_name'
# One file, top-level code is executed; modules group namespaces
module App
  VERSION = "1.0"
end

require "json"                      # stdlib
require_relative "app/orders"       # local file

# The last expression in a file/method is its value (implicit return)
```

## Variables, symbols, strings

```ruby
name = "Ada"                         # local variable (snake_case)
CONST = 42                           # constant (uppercase)
$global = 1                          # global (avoid)
@instance = :default                 # instance variable on self
@@class_var = 0                      # class variable (usually avoid)

x = nil
y = false
# only nil and false are falsy; 0, "", [] are TRUTHY

sym = :status                        # symbol: interned immutable identifier
h = { status: "new", total: 10 }     # new hash syntax uses symbols as keys

first, *rest = [1, 2, 3]             # destructuring ("multiple assignment")
a, b = b, a                          # swap

greeting = "Hello, #{name}!"         # interpolation in double quotes
literal  = 'Hello, #{name}'          # single quotes: literal, no interpolation
multi = <<~TEXT
  heredoc with indentation stripped
TEXT

# frozen_string_literal: true         # top magic comment: strings immutable by default
```

## Hashes and arrays

```ruby
list = [1, 2, 3]
list << 4                            # append
list.map { |n| n * 2 }               # => [2, 4, 6, 8] (blocks are everywhere)
list.select(&:even?)                 # symbol-to-proc shorthand
list.reduce(0) { |sum, n| sum + n }  # fold
list.first(2)                        # [1, 2]
list.each_with_index { |n, i| puts "#{i}: #{n}" }

person = { name: "Ada", age: 36 }    # symbol-keyed hash
person[:name]                        # "Ada"
person.fetch(:email, "none")         # default if missing; fetch raises unless default/block
person.merge(age: 37)                # non-mutating; merge! mutates

person.each do |key, value|          # hash iteration yields [key, value]
  puts "#{key}=#{value}"
end

# ranges
(1..5).to_a                          # [1,2,3,4,5] inclusive
(1...5).to_a                         # [1,2,3,4] exclusive
```

## Control flow and pattern matching

```ruby
if ok
  puts "yes"
elsif count > 1
  puts "many"
else
  puts "no"
end

puts "big" if count > 10             # modifier form
result = ok ? "yes" : "no"
value = input || "default"           # || treats nil/false as missing
safe = user&.profile&.name           # safe navigation operator (2.3+)

unless done                           # unless = if not
  work
end

case status
when "new", "open" then puts "active"
when "done" then puts "closed"
else puts "unknown"
end

# pattern matching (3.0+) — structural, with binding
case payload
in { type: "order", items: [first, *rest] }
  puts first
in [Integer => n, String => s]
  puts "#{n} #{s}"
else
  puts "no match"
end
```

## Methods, blocks, procs, lambdas

```ruby
def greet(name, greeting = "Hi", loud: false)   # default + keyword args
  text = "#{greeting}, #{name}"
  loud ? text.upcase : text                     # implicit return
end

def sum(*nums) = nums.sum                       # endless method (3.0+)

def with_retry(times: 3)                        # block via yield
  attempts = 0
  begin
    attempts += 1
    yield
  rescue StandardError
    retry if attempts < times
  end
end

with_retry { fetch_data }                       # block literal

def takes_block(&blk)                           # capture block as Proc
  blk.call(1, 2)
end

square = ->(n) { n * n }                        # lambda (strict arity, return exits lambda)
square.call(4)                                  # 16
double = proc { |n| n * 2 }                     # proc: permissive arity (avoid)
```

## Classes, modules, mixins

```ruby
module Loggable                                  # module: mixin + namespace
  def log(msg) = puts("[#{self.class}] #{msg}")
end

class Account
  include Loggable                               # instance methods as mixin
  attr_reader :owner, :balance                  # getters
  attr_accessor :status                         # getters + setters
  attr_writer :note

  @@count = 0                                   # class variable (shared)
  def self.count = @@count                      # class method

  def initialize(owner, balance = 0)            # constructor
    @owner = owner
    @balance = balance
    Account.increment
  end

  def deposit(amount)                           # last expression returned
    raise ArgumentError, "negative" if amount.negative?
    @balance += amount
  end

  def to_s = "Account(#{@owner}: #{@balance})"
end

class Savings < Account                         # single inheritance
  def initialize(owner, rate: 0.02)
    super(owner)
    @rate = rate
  end
end
```

## Exceptions and `ensure`

```ruby
begin
  risky
rescue ArgumentError => e                       # catch specific class
  warn e.message
rescue StandardError => e                       # catch-all
  retry                                         # re-run begin (careful with loops)
else
  puts "no error"
ensure                                          # always runs (like finally)
  cleanup
end

def risky
  raise "boom"                                  # RuntimeError
  # raise ArgumentError, "bad input"
end

# block-based resource management: file auto-closed even on error
File.open("data.txt", "r") do |f|
  puts f.read
end
```

## Unique-syntax cheat sheet

| Feature | Syntax | Note |
|---|---|---|
| Symbol | `:name` / `name:` in hashes | interned immutable identifier |
| Block | `xs.map { \|x\| x * 2 }` | `do..end` for multi-line |
| Symbol-to-proc | `xs.select(&:even?)` | shorthand for `{ \|x\| x.even? }` |
| Implicit return | last expression | no `return` needed |
| Safe navigation | `a&.b` | nil-safe call chain |
| Splat | `*args`, `**opts` | args/opts unpacking |
| Keyword args | `def f(a:, b: 1)` | required/optional keywords |
| Endless method | `def f(x) = x * 2` | Ruby 3.0+ |
| Pattern matching | `case x; in {k: v}` | structural patterns (3.0+) |
| `attr_accessor` | `attr_accessor :name` | generates getter/setter |
| Mixin | `include SomeModule` | multiple "inheritance" via modules |
| `&:method` | `map(&:upcase)` | turns symbol into block |
| Heredoc squiggly | `<<~TEXT` | dedented heredoc |
| `each_with_object` | `xs.each_with_object({}) { … }` | build a collection |
| Range | `1..5` / `1...5` | inclusive / exclusive |
| `=~` regex match | `str =~ /pat/` | regex in syntax (Perl heritage) |

## Things Ruby does NOT have

- No enforced static types (RBS/Sorbet optional) and no compile step.
- No true parallel CPU threads in MRI — the GVL serializes Ruby bytecode; use processes, Ractors (experimental usage), or Ractors/jobs.
- No interfaces or multiple class inheritance — modules/mixins + duck typing instead.
- No method overloading by signature (optional/default args instead); no function keyword — methods belong to objects (top-level methods become private `Object` methods).
- No `defer`; `ensure` + block-taking methods (File.open) handle cleanup.
- No tail-call optimization by default (can be enabled with `RubyVM::InstructionSequence.compile_option`).
- No `const` for locals; capitalized names are constants (reassignable with warnings, not immutable).
- No built-in async/await like JS; Fiber Scheduler gives cooperative concurrency with I/O libraries (Async gem).

## Pitfalls worth internalizing

- **Truthiness surprises** — `0`, `""`, `[]` are truthy; only `nil`/`false` are falsy. Never test `if x` expecting "non-empty".
- **`==` vs `equal?` vs `eql?`** — `==` is value equality (can be overridden), `equal?` is identity, `eql?`/`hash` drive Hash/Set keys.
- **Mutating vs non-mutating methods** — `sort` vs `sort!`, `map` vs `map!`, `gsub` vs `gsub!`; bang methods mutate and may return `nil` when nothing changed.
- **Symbols vs strings as hash keys** — `{ name: 1 }` is `{:name => 1}`; `h["name"]` returns `nil`; be consistent (or use `HashWithIndifferentAccess` in Rails).
- **`method_missing` and `respond_to_missing?`** — metaprogramming DSLs can hide real method calls; keep it out of hot paths and debug with care.
- **Open classes** — monkey-patching core classes is global; use refinements or gems carefully.
- **`nil` method errors** — `NoMethodError` on nil is the classic runtime crash; use `&.`, `fetch`, and `find_by`/`where` awareness in Rails.
- **Global mutable state and class variables** — `@@var` is shared across subclasses and thread-unsafe; prefer constants/class instance variables.
- **Blocks vs procs vs lambdas** — `return` inside a proc returns from the enclosing method; lambdas have strict arity and local `return`.
- **Frozen string literals** — without the magic comment, string literals are mutable and shared; use `frozen_string_literal: true` and `#dup` when mutating.
- **Rails callbacks and N+1 queries** — ActiveRecord is convenient but easy to turn into hidden queries; use `includes`/`preload` and watch logs.
