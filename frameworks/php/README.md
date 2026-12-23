# PHP — frameworks

PHP frameworks range from full-stack (Laravel, Symfony, CakePHP, Yii) to micro (Slim, CodeIgniter). Modern PHP 8.x has narrowed the gap with other backend languages, but framework choice still drives employability and architecture.

## What each framework is mostly for

| Framework | Mostly for | Notes |
|---|---|---|
| Laravel | Full-stack web apps, SaaS, APIs, admin dashboards | Eloquent ORM, queue/jobs, auth, Blade, Reactor/Hotwire-style tools; largest PHP framework community |
| Symfony | Large, long-lived enterprise apps and reusable components | Components used by Laravel/Drupal; DI container, Messenger, console, security |
| Slim | Small APIs and microservices | Minimal PSR-7/PSR-15 framework; you pick ORM/templating/etc. |
| CodeIgniter | Lightweight MVC apps, shared hosting, legacy-friendly projects | Small footprint, simple setup, fewer modern features |
| Yii 2 | Legacy/enterprise CRUD apps and admin backends | Gii code generation, ActiveRecord; maintenance-only future (EOL 2027) |
| CakePHP | Convention-driven MVC apps | Batteries-included CRUD, migrations, ORM; smaller ecosystem |

## Popularity and employability

**Ranked (most → least):**

1. **Laravel** — the dominant PHP framework and the largest share of PHP job ads; default for new PHP projects.
2. **Symfony** — second; strong in enterprise, Drupal/magento-adjacent roles and larger long-lived systems.
3. **CodeIgniter** — still common in legacy/small-business and shared-hosting work; declining for new projects.
4. **Slim** — used for APIs/microservices; moderate job mentions, often alongside a larger ecosystem.
5. **Yii 2** — legacy presence in enterprise CRUD; dwindling demand as it heads to EOL.
6. **CakePHP** — niche; smaller job market, mostly existing projects.

## Learning curve (hardest → easiest)

1. **Symfony** — biggest surface area: DI container, bundles, services, annotations/attributes, Messenger, Doctrine; requires understanding the architecture.
2. **Laravel** — very approachable docs, but "Laravel magic" (facades, Eloquent, service container, queues, events) is a lot to master; mid-level is easy, expertise takes time.
3. **CakePHP** — convention-heavy ORM and MVC; moderate.
4. **Yii 2** — ActiveRecord + Gii + config-galore; legacy patterns add friction.
5. **CodeIgniter** — small, traditional MVC; easy to start.
6. **Slim** — minimal; easiest if you know HTTP/PSR concepts, though you must assemble the rest yourself.

## Best overall

**Laravel** — best overall and most chosen. Reasons: it covers nearly every product need out of the box (Eloquent, migrations, queues/Horizon, auth/Sanctum, validation, Blade, events, scheduler, Reverb websockets), has the best documentation and tutorial ecosystem in PHP, the largest package community, and dominates PHP job listings — which lowers hiring and onboarding risk.

**Alternatives:** **Symfony** for large enterprise systems where structure and reusable components matter (and for any project built on Symfony components); **Slim** for small APIs; **CodeIgniter** for cheap/shared hosting or simple legacy-friendly apps; **CakePHP** in existing estates; **Yii 2** only for maintenance.
