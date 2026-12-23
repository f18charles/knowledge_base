# Perl — frameworks

Perl's web ecosystem is mature and mostly legacy-weighted. Mojolicious is the modern default, Catalyst is the classic enterprise MVC, Dancer2 is the lightweight option, and Plack is the PSGI foundation many of them run on.

## What each framework is mostly for

| Framework | Mostly for | Notes |
|---|---|---|
| Mojolicious | Modern full-stack web apps, realtime (WebSockets), JSON APIs | Single-file apps to full MVC; built-in event loop, templates, WebSockets, testing; no CPAN deps beyond core |
| Catalyst | Large, structured MVC applications (legacy enterprise) | Moose-based, highly extensible, plugin ecosystem; heavier and older |
| Dancer2 | Small/medium web apps and simple APIs | Lightweight, Sinatra-like DSL, easy routing; moderate plugin set |
| Plack | PSGI interface/toolkit and deployment layer | Not a full framework; `plackup`, middleware, adapters; the Rack equivalent Perl apps run on |

## Popularity and employability

**Ranked (most → least):**

1. **Mojolicious** — the most actively maintained and recommended modern Perl web framework; most new Perl web work targets it.
2. **Catalyst** — still present in large legacy enterprise estates; job mentions are mostly maintenance roles.
3. **Dancer2** — well liked for small projects; limited job demand.
4. **Plack** — ubiquitous underneath Perl web deployments, but rarely a standalone job requirement.

**Employability note:** Perl backend job demand is small and declining; most roles are maintenance of existing systems. In those roles Catalyst or Mojolicious experience is the relevant keyword, plus Plack/PSGI deployment familiarity.

## Learning curve (hardest → easiest)

1. **Catalyst** — Moose OOP, plugins, context/dispatch model, configuration and larger architecture; the steepest.
2. **Mojolicious** — large feature set (routes, templates, event loop, WebSockets, testing, deployment commands) but excellent docs and a very approachable single-file mode.
3. **Dancer2** — small Sinatra-style DSL; easy routing and templates, though you choose/add the rest.
4. **Plack** — minimal, but PSGI concepts and middleware wiring are low-level; easiest if you already know Rack-style interfaces.

## Best overall

**Mojolicious** — best overall and the modern default. Reasons: it is actively maintained, needs only Perl core, and bundles everything a web app needs (routing, templates/embedded Perl, JSON, WebSockets, non-blocking event loop, testing tools) so you can start with a single file and scale to a structured app. It is the framework new Perl web projects choose most.

**Alternatives:** **Catalyst** only for existing enterprise applications or when its Moose/plugin architecture is already in place; **Dancer2** for small internal apps/simple APIs; **Plack** as the deployment/PSGI layer beneath your app.
