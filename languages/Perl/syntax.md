---
title: Perl Syntax
type: language
status: draft
confidence: medium
sources:
  - https://perldoc.perl.org/perlintro
  - https://perldoc.perl.org/perlsub
  - https://perldoc.perl.org/perlre
tags: [languages, perl, syntax]
created: 2026-12-23
updated: 2026-12-23
---

# Perl syntax

Perl 5 is a dynamically typed, interpreted language built around three ideas: sigils, context, and "There's More Than One Way To Do It." Its hallmark is integrating regular expressions into the syntax itself; its cost is syntax that can look like line noise without discipline. Modern Perl (5.20–5.42) adds signatures, `//`, postfix dereferencing, `say`, and experimental `class` syntax, but most production code is a mix of old and new idioms.

## Brief history

- **1987** — Larry Wall releases Perl 1.0 as a Unix text-processing tool (replacing `awk`/`sed`/shell). Perl 4 (1991) and **Perl 5 (1994)** follow; Perl 5 is a complete rewrite and remains the living Perl today.
- **1994–2000** — CPAN launches (1995); Perl becomes the dominant web/CGI language; `use strict`/`use warnings` culture grows; mod_perl embeds Perl in Apache.
- **2000–2006** — Perl 6 is announced (2000) as a redesign; development drags on. Perl 5.8/5.10 add Unicode, `state`, lexical `$_`, defined-or `//`, named captures.
- **2010–2015** — Perl 5.12–5.22: `say`, version strings, `__SUB__`, subroutine signatures (5.20), safe signals, postfix dereferencing (5.20). Moose/Moo and Mojolicious mature.
- **2015–2019** — 5.24–5.30: `//=`; `isa` operator (5.32); Perl 6 is renamed **Raku** (2019) and becomes a separate language — Perl 5 keeps its name and continues.
- **2020–2025** — Perl 5.34 `try`/`catch` (experimental), `isa`; 5.36 iterating over multiple values, `builtin`; 5.38 experimental `class` keyword, `export`; 5.40/5.42 continue modernizing. Perl 5 releases yearly.
- **Today** — "Perl" means Perl 5; Raku is distinct. Perl remains strong in sysadmin, bioinformatics, and legacy web.

## Feature overview

What Perl 5 hands you, grouped. Each item is shown syntactically in the sections below.

**Sigils and data types**
- `$scalar`, `@array`, `%hash`, `&code`, `*glob` — the sigil marks the type and (in expressions) the context
- Scalars: numbers, strings, `undef`; references to arrays/hashes (`$ref = \@arr`)
- Lists and hashes (ordered key/value maps); slices (`@h{@keys}`)
- Context sensitivity: list context, scalar context, void context — functions can behave differently

**Strings, regex, and input**
- Interpolation (`"$x @arr"`), concatenation `.`, repetition `x`
- Built-in regex operators: `m//`, `s///`, `tr///`, split/join, named captures `(?<name>...)`
- Default variable `$_` with `while (<>)` and implicit loops; `-ne`/`-pe` one-liners

**Functions and OOP**
- `sub` with `@_` args; signatures (`sub f($a, $b)`) since 5.20
- References and `->` method/call syntax: `$obj->method($x)`, `$ref->[0]`, `$ref->{key}`
- Packages as classes; blessed references (`bless $ref, $class`); roles via Moose/Moo
- `my` lexical scope, `our` package scope, `state` persistent lexical

**Modules and tooling**
- CPAN, `cpanm`, `use`/`require`; `use strict; use warnings;` are mandatory in new code
- `perlbrew`, `prove` (TAP), `Test::More`, `Devel::NYTProf`
- Web: Mojolicious, Catalyst, Dancer, Plack/PSGI; DB: `DBI`/`DBD::*`, `DBIx::Class`

**Deliberately missing**
- No static typing or compile step; no native async/await; no built-in threading model to rely on
- No enforced OOP encapsulation (blessed refs + conventions); no `const` (use `Readonly`/`:const`)
- No standard Unicode string type distinction at the language level (strings are byte/character depending on layers), no memory safety guarantees (XS is C)

## Outline

- Scripts, strict/warnings, subroutines
- Scalars, arrays, hashes, references
- Strings, interpolation, regex
- Control flow and loops, `$_`
- Subroutines and signatures
- Packages, blessed refs, OOP
- File I/O and `try`/`catch`
- Unique-syntax cheat sheet
- Pitfalls

## Scripts, strict/warnings, subroutines

```perl
#!/usr/bin/env perl
use v5.40;                      # enables strict, warnings, say, signatures, etc.
use feature 'signatures';
no warnings 'experimental::signatures';

print "Hello, world!\n";
say "say adds newline";         # say is like print with \n (v5.10+)

# one-liners (shell): perl -ne 'print if /error/' app.log
#                     perl -pi -e 's/foo/bar/g' *.txt
```

## Scalars, arrays, hashes, references

```perl
my $name = "Ada";               # scalar
my $count = 3;
my $price = 9.99;
my $nothing = undef;

my @list = (1, 2, 3);           # array
push @list, 4;                  # append
my $first = $list[0];           # index -> $ (scalar element)
my $len = @list;                # array in scalar context = length (4)

my %map = (a => 1, b => 2);     # hash (unordered key-value pairs)
my $a = $map{a};                # $ because a single value
$map{c} = 3;
my @keys = keys %map;           # list context

# references: a scalar holding a pointer to a data structure
my $aref = [1, 2, 3];           # array ref (anonymous array)
my $href = { name => "Ada", age => 36 };  # hash ref
my $x = $aref->[1];             # arrow dereference: 2
my $y = $href->{name};          # "Ada"
my @nested = @$aref;            # or @{ $aref }

# hashes of arrays / nested structures
$href->{tags} = ["a", "b"];
print $href->{tags}[0], "\n";   # arrow may be omitted between subscripts

# slices
my @vals = @$aref[0, 2];        # (1, 3)
my @mapvals = @map{qw(a b)};    # values for keys a, b
```

## Strings, interpolation, regex

```perl
my $greeting = "Hello, $name!\n";      # double quotes interpolate
my $literal  = 'Hello, $name\n';       # single quotes: literal
my $concat   = "a" . "b";              # . concatenates
my $repeat   = "ab" x 3;               # "ababab"
my $count2   = @list + 0;              # numeric context

# regex: integrated into the language
if ($name =~ /^A/) { print "starts with A\n"; }
$name =~ s/Ada/Grace/;                 # substitute
my ($user, $host) = split /@/, "ada@example.com";
my $joined = join ",", @list;

# named captures
if ($line =~ /(?<key>\w+)=(?<val>\d+)/) {
    print "$+{key} -> $+{val}\n";
}

# tr: transliteration
(my $lower = $name) =~ tr/A-Z/a-z/;

# regex modifiers: /i case-insensitive, /m multiline, /s dotall, /x readable, /g global
while ($text =~ /(\w+)/g) { print "$1\n"; }
```

## Control flow and loops, `$_`

```perl
if ($x > 1) { ... }
elsif ($x == 1) { ... }
else { ... }

unless ($done) { ... }                  # unless = if not
print "big\n" if $x > 10;               # statement modifier
my $val = $input // "default";          # defined-or (not just falsy)
my $label = $ok ? "yes" : "no";

for my $i (0..2) { print "$i\n"; }      # C-style for(;;) also exists
foreach my $item (@list) { ... }
while (my $line = <STDIN>) { chomp $line; ... }   # read lines
until ($done) { ... }

# default variable $_: many operations act on it implicitly
for (@list) { print if /foo/; }         # same as for my $x (...) { print $x if $x =~ /foo/ }
while (<$fh>) { chomp; push @lines, $_; }

# last / next / redo = break / continue / re-run
for (1..10) {
    next if $_ % 2 == 0;
    last if $_ > 7;
    print "$_\n";
}
```

## Subroutines and signatures

```perl
sub add {                       # classic: args in @_
    my ($a, $b) = @_;
    return $a + $b;
}

use feature 'signatures';
sub add2 ($a, $b = 0) {         # signatures (5.20+, stable in 5.36+)
    return $a + $b;
}

sub greet (Str $name) { ... }   # types are optional and experimental

my $double = sub { $_[0] * 2 }; # anonymous sub
$double->(3);                   # 6

my $square = sub { my $n = shift; $n * $n };  # shift @_ = first arg

sub sum {                       # list arg: slurp @_ into array
    my @nums = @_;
    my $total = 0;
    $total += $_ for @nums;
    return $total;
}

my $code = \&add;               # code reference; call as $code->(1, 2)
```

## Packages, blessed refs, OOP

```perl
package Account;

sub new {                       # constructor: bless a hash ref into the class
    my ($class, %args) = @_;
    my $self = {
        owner   => $args{owner} // "unknown",
        balance => 0,
    };
    return bless $self, $class;
}

sub deposit {
    my ($self, $amount) = @_;
    die "negative amount" if $amount < 0;
    $self->{balance} += $amount;
    return $self;
}

sub balance { $_[0]->{balance} }

package main;

my $acct = Account->new(owner => "Ada");   # class method call
$acct->deposit(50);                         # instance method call
print $acct->balance, "\n";                 # 50

# inheritance: @ISA and `parent`
# package Savings;
# use parent -norequire, 'Account';
```

## File I/O and `try`/`catch`

```perl
open my $fh, '<', 'data.txt' or die "open failed: $!";
while (my $line = <$fh>) {
    chomp $line;
    print "$line\n";
}
close $fh;

# lexical filehandles + 3-arg open are the safe modern form (never `open FH, "$file"`)

open my $out, '>', 'out.txt' or die $!;
print $out "hello\n";
close $out;

use experimental 'try';
try {
    die "boom\n";
}
catch ($e) {
    warn "caught: $e";
}

# DBI (the standard database interface)
use DBI;
my $dbh = DBI->connect("dbi:SQLite:dbname=app.db", "", "", { RaiseError => 1 });
my $sth = $dbh->prepare("SELECT id FROM orders WHERE id = ?");
$sth->execute($id);
my $rows = $sth->fetchall_arrayref;
```

## Unique-syntax cheat sheet

| Feature | Syntax | Note |
|---|---|---|
| Sigils | `$x`, `@a`, `%h` | scalar, array, hash (and `&sub`, `*glob`) |
| Context | `my $n = @list;` | array in scalar context = count |
| Default var | `$_` | implicit topic for loops/regex |
| Regex match | `$s =~ /pat/` | built into syntax |
| Substitution | `s/old/new/g` | `/g` global, `/i` etc. |
| Transliteration | `tr/a-z/A-Z/` | character mapping |
| Range | `0..9` | list of numbers |
| Quote words | `qw(a b c)` | list of strings |
| Defined-or | `$x // $y` | vs `\|\|` (falsy) |
| References | `$ref = [1,2]`, `{k => 1}` | `->` dereference |
| Blessing | `bless $self, $class` | constructor-based OOP |
| Statement modifier | `print if $ok;` | postfix `if`/`unless`/`for` |
| `shift` in sub | `my $n = shift;` | pop first arg from `@_` |
| `=~` with `/x` | `m/ a b c /x` | whitespace-insensitive regex |
| `-ne` one-liner | `perl -ne 'print if /x/'` | stdin line loop |
| `-pi -e` | `perl -pi -e 's/a/b/' f` | in-place edit |

## Things Perl does NOT have

- No static types or compile-time type checking; signatures are runtime-ish and types are optional/experimental.
- No built-in async/await; async is via event loops (Mojolicious/IO::Async/AnyEvent) or forks.
- No reliable built-in threads for parallelism (ithreads copy data and are discouraged).
- No enforced private/public OOP encapsulation; it's conventions (`$self`) and lexical closures.
- No `const` keyword; immutable data via `Readonly`, `Const::Fast`, or XS.
- No Unicode string type distinction — strings are bytes or characters depending on I/O layers (`binmode`/`use open`).
- No memory safety guarantee when using XS (C extensions).
- No default exception objects — `die` throws strings or blessed objects; `eval { }` handles them classically.

## Pitfalls worth internalizing

- **Always `use strict; use warnings;`** — without them, typos create globals and silent bugs; `use v5.36+` turns both on.
- **`@_` aliasing** — `@_` elements are aliases to caller variables; unpack with `my (...) = @_` before mutating.
- **List vs scalar context surprises** — `my $x = (1, 2, 3)` gives `3` (last item), not a list; `print (1+2)*3` parses wrongly.
- **`or` vs `||` precedence** — `open(...) or die` is correct because `or` binds looser than `=`.
- **Hash key autoquoting old strings** — barewords like `$h{foo}` mean `"foo"`; always quote keys in modern code (`$h{"foo"}`).
- **Two-arg open and shell injection** — use 3-arg `open my $fh, '<', $file` and list-form `system { $cmd } @args`.
- **`eval` string vs block** — never `eval $user_input` (code injection); use `eval { ... }` for exceptions and `Try::Tiny`/`try-catch`.
- **Regex backtracking** — catastrophic backtracking can hang on crafted input; anchor/limit patterns, use timeouts.
- **`$_` surprises** — nested loops reusing `$_` clobber each other; use lexical loop variables.
- **References and autovivification** — `$h{a}{b} = 1` auto-creates nested hashes; checking `exists`/`defined` matters.
- **`bless` and `ref`** — class checks via `ref $obj` are strings; use `isa` or `Scalar::Util::blessed`.
- **Dependency drift on CPAN** — pin versions with `cpanfile`/`Carton`; old XS modules may fail on modern Perl/compilers.
