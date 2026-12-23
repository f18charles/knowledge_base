---
title: Django Syntax
type: framework
status: draft
confidence: medium
sources:
  - https://docs.djangoproject.com/en/5.2/
  - https://docs.djangoproject.com/en/5.2/topics/
  - https://docs.djangoproject.com/en/5.2/ref/
tags: [frameworks, python, django, syntax]
created: 2026-12-23
updated: 2026-12-23
---

# Django syntax

Django is a "batteries-included" Python web framework: instead of composing libraries for routing, ORM, templates, auth, and admin, you configure a project made of apps and fill in conventional files (`settings.py`, `urls.py`, `models.py`, `views.py`, `forms.py`). The syntax is mostly declarative convention — model fields drive migrations, URL patterns map to views, middleware wraps a `get_response` callable, and settings are a Python module.

## Brief history

- **2003–2008** — Built at the Lawrence Journal-World, open-sourced in 2005; 1.0 (2008) establishes the "batteries-included" contract with admin, ORM, and `manage.py`.
- **2014–2019** — Built-in migrations (1.7), `AppConfig` (1.9), and 2.0's `path()` URL syntax replacing regex `url()`.
- **2020–2022** — ASGI (3.0), async views and async middleware hooks (3.1), async ORM methods (4.2 LTS).
- **2023–today** — 5.0 adds `db_default`/`GeneratedField`, 5.1 adds `LoginRequiredMiddleware` and `CheckConstraint(condition=...)`, 5.2 LTS adds composite primary keys; 6.0 (Dec 2025) adds template partials and a tasks framework. This note targets 5.x.

## Feature overview

**Routing and views** — `path()`/`re_path()` URLconfs, `include()`, named routes; function views, generic CBVs (`ListView`, `DetailView`), `async def` views; `@login_required` or 5.1's `LoginRequiredMiddleware`.
**Data layer** — models with fields, relations, `Meta` constraints/indexes; migrations from model diffs plus data migrations; lazy QuerySets (`filter`, `select_related`, `prefetch_related`, `annotate`, `F`, `Q`) and async methods (`aget`, `acreate`, `async for`).
**Pipeline and tooling** — sync/async middleware, in-process signals, forms, autoescaped templates, static files, `manage.py` commands, `django.test`/`pytest-django`, and the auto-generated admin; JSON APIs via Django REST Framework (separate package).

## Outline

Routing/settings/views → models/migrations/queries → configuration/DI → middleware/signals → forms/DRF/errors → async → testing → cheat sheet → deliberately missing → pitfalls.

## Settings, URL routing, and views

```python
# config/settings.py (excerpt)
SECRET_KEY = os.environ["DJANGO_SECRET_KEY"]; DEBUG = os.environ.get("DJANGO_DEBUG", "0") == "1"
INSTALLED_APPS = ["django.contrib.admin", "django.contrib.auth", "django.contrib.contenttypes", "django.contrib.sessions",
                  "django.contrib.messages", "django.contrib.staticfiles", "polls.apps.PollsConfig"]
MIDDLEWARE = ["django.middleware.security.SecurityMiddleware", "django.contrib.sessions.middleware.SessionMiddleware",
              "django.middleware.csrf.CsrfViewMiddleware", "django.contrib.auth.middleware.AuthenticationMiddleware",
              "django.contrib.auth.middleware.LoginRequiredMiddleware"]   # 5.1+: deny by default; order matters
DATABASES = {"default": {"ENGINE": "django.db.backends.postgresql", "NAME": os.environ["PGDATABASE"],
                         "USER": os.environ["PGUSER"], "PASSWORD": os.environ["PGPASSWORD"], "CONN_MAX_AGE": 60}}
# config/urls.py: urlpatterns = [path("admin/", admin.site.urls), path("polls/", include("polls.urls"))]
# polls/urls.py
app_name = "polls"                                       # namespaces reverse() as "polls:detail"
urlpatterns = [path("", views.QuestionListView.as_view(), name="list"),
               path("<int:pk>/", views.question_detail, name="detail"),   # <int:pk> is a path converter
               path("<int:pk>/vote/", views.vote, name="vote")]
```

```python
# polls/views.py
def question_detail(request, pk: int):
    question = get_object_or_404(Question.objects.prefetch_related("choices"), pk=pk)   # eager load
    return render(request, "polls/detail.html", {"question": question})

def vote(request, pk: int):
    question = get_object_or_404(Question, pk=pk)
    updated = request.POST.get("choice") and Choice.objects.filter(        # atomic UPDATE ... WHERE:
        pk=request.POST["choice"], question=question).update(votes=F("votes") + 1)   # no read-modify-write race
    return redirect("polls:detail", pk=question.pk) if updated else HttpResponse("Invalid choice", status=400)

class QuestionListView(ListView):                        # generic CBV
    model, paginate_by = Question, 20
    queryset = Question.objects.filter(is_active=True).prefetch_related("choices")   # avoids N+1
```

## Models, migrations, and queries

```python
# polls/models.py
class Question(models.Model):
    question_text = models.CharField(max_length=200)
    pub_date = models.DateTimeField("date published", default=timezone.now, db_index=True)
    is_active = models.BooleanField(default=True)
    class Meta:
        ordering = ["-pub_date"]
        constraints = [models.CheckConstraint(condition=~models.Q(question_text=""), name="q_text_not_empty")]
        # 5.1+: condition= replaces the deprecated check= keyword
class Choice(models.Model):
    question = models.ForeignKey(Question, on_delete=models.CASCADE, related_name="choices")
    choice_text = models.CharField(max_length=200)
    votes = models.IntegerField(default=0)

# Lazy QuerySets; select_related = JOIN for FKs, prefetch_related = extra IN query for M2M/reverse
recent = Question.objects.filter(pub_date__year=2026, is_active=True).order_by("-pub_date")[:5]
popular = Question.objects.annotate(n=Count("choices")).filter(n__gte=2)    # multi-valued relation -> annotate
with transaction.atomic():                               # multi-write invariant: all or nothing
    q = Question.objects.create(question_text="Atomic?"); Choice.objects.create(question=q, choice_text="Yes")
# Data migration (polls/migrations/0002_backfill.py) uses historical models from apps.get_model(...)
def backfill(apps, schema_editor):
    apps.get_model("polls", "Question").objects.filter(pub_date__isnull=True).update(pub_date=timezone.now())
# Migration: dependencies = [("polls", "0001_initial")]; operations = [migrations.RunPython(backfill, migrations.RunPython.noop)]
# CLI: python manage.py makemigrations polls && python manage.py migrate
```

## Configuration and dependency wiring

```python
# No DI container: module imports + settings + the app registry. ready() runs once when the app is populated.
class PollsConfig(AppConfig):
    default_auto_field, name = "django.db.models.BigAutoField", "polls"
    def ready(self):
        from . import signals                           # noqa: F401 -> registers @receiver handlers

# Environment-specific values are read lazily from django.conf.settings; tests swap them per test:
#   @override_settings(EXTERNAL_API_KEY="test-key")  (from django.test import override_settings)
```

## Middleware and signals

```python
# polls/middleware.py — __init__ runs once with the next callable; __call__ runs per request
class TimingMiddleware:
    def __init__(self, get_response):
        self.get_response = get_response
    def __call__(self, request):
        started = time.perf_counter()
        response = self.get_response(request)           # everything after here runs on the way out
        logger.info("%s %s %.1fms", request.method, request.path, (time.perf_counter() - started) * 1000)
        return response

# polls/signals.py — in-process, synchronous; .update()/bulk_create bypass post_save
@receiver(post_save, sender=Question)
def invalidate_list_cache(sender, instance, **kwargs):
    cache.delete("question_list")
```

## Forms, serializers, and errors

```python
# polls/forms.py — validation at the edge: forms for HTML, DRF serializers for JSON
class QuestionForm(forms.ModelForm):
    class Meta:
        model, fields = Question, ["question_text"]
    def clean_question_text(self):                      # per-field hook; raise ValidationError on bad input
        if len(text := self.cleaned_data["question_text"].strip()) < 5:
            raise forms.ValidationError("Question must be at least 5 characters.")
        return text

class QuestionSerializer(serializers.ModelSerializer):  # pip install djangorestframework
    choices = ChoiceSerializer(many=True, read_only=True)
    class Meta:
        model, fields = Question, ["id", "question_text", "pub_date", "is_active", "choices"]

class QuestionViewSet(viewsets.ModelViewSet):
    queryset, serializer_class = Question.objects.prefetch_related("choices"), QuestionSerializer
    permission_classes = [permissions.IsAuthenticatedOrReadOnly]
# router = DefaultRouter(); router.register("questions", QuestionViewSet, basename="question")
# urlpatterns = [path("api/v1/", include(router.urls))]; custom errors via REST_FRAMEWORK["EXCEPTION_HANDLER"]
```

## Async views and concurrency

```python
# Async views await I/O. The ORM is sync-first: in async code use aget/afilter/async for, or sync_to_async.
async def question_detail_async(request, pk: int):
    try:
        question = await Question.objects.aget(pk=pk)
    except Question.DoesNotExist:
        raise Http404
    choices = [c async for c in question.choices.all()]
    return render(request, "polls/detail.html", {"question": question, "choices": choices})
# question = await sync_to_async(legacy_sync_helper)(pk)  # plain sync ORM calls raise SynchronousOnlyOperation
```

## Testing

```python
# tests/test_polls.py — pytest-django: @pytest.mark.django_db wraps each test in a rolled-back transaction
@pytest.mark.django_db
def test_vote_increments_once(client):
    q = Question.objects.create(question_text="Tabs or spaces?")
    choice = q.choices.create(choice_text="Tabs")
    response = client.post(reverse("polls:vote", args=[q.pk]), {"choice": choice.pk})
    assert response.status_code == 302
    choice.refresh_from_db()                             # F() updated the DB, not the in-memory instance
    assert choice.votes == 1
```

## Unique-syntax / API cheat sheet

| Feature | Syntax | Note |
|---|---|---|
| Route with converter | `path("<int:pk>/", view, name="detail")` | converters: `str`, `int`, `slug`, `uuid`, `path` |
| Model relation | `models.ForeignKey(Q, on_delete=models.CASCADE)` | `on_delete` is mandatory |
| Lazy query | `Question.objects.filter(...).order_by(...)` | evaluates on iteration/`list()`/`len()` |
| Eager load | `.select_related("fk")` / `.prefetch_related("m2m")` | FK JOIN vs separate IN query |
| Atomic update | `.filter(pk=...).update(votes=F("votes") + 1)` | no read-modify-write race |
| Transaction | `with transaction.atomic():` | rolls back on exception |
| Middleware | `__init__(self, get_response)` / `__call__(self, request)` | async via `__acall__` + `async_capable = True` |
| Signal | `@receiver(post_save, sender=Model)` | skipped by `.update()`/`bulk_create` |
| Async view | `async def view(request)` | ORM needs `aget`/`async for`/`sync_to_async` |
| Test | `client.get(...)`, `@pytest.mark.django_db` | `override_settings` for config |

## Deliberately missing

- No DI container — dependencies are imports, `settings`, and the app registry; tests override settings.
- No built-in JSON API, serializers, or OpenAPI — DRF, django-ninja, or drf-spectacular are separate.
- No body validation outside forms/DRF serializers; raw `json.loads(request.body)` is unvalidated.
- No built-in background job runner in 5.x (Celery/RQ; 6.0 adds `django.tasks`); signals are synchronous.
- No async-first ORM; no built-in WebSockets/SSE (Django Channels is an add-on); no SPA/GraphQL support.

## Pitfalls worth internalizing

- **N+1 queries.** Iterating `question.choices.all()` fires a query per question; use `prefetch_related`/`select_related` and check with `assertNumQueries`.
- **Lazy QuerySets and stale instances.** `F()` updates the DB but not the Python object; `len(qs)` and iterating twice cost queries.
- **`SynchronousOnlyOperation`.** The sync ORM inside `async def` raises; use `aget`/`async for` or `sync_to_async`.
- **Signals don't fire everywhere.** `update()`, `bulk_create()`, `bulk_update()`, and raw SQL skip `post_save`.
- **Lost updates.** `obj.save()` writes all fields; use `.update(...)`, `select_for_update()` inside `atomic()`, or optimistic locking.
- **Migration locks.** Large-table indexes/columns lock in Postgres; use `AddIndexConcurrently`, nullable-first steps, and separate data migrations.
- **Security defaults only hold if kept.** `DEBUG=True`, missing `ALLOWED_HOSTS`, CSRF exemptions, insecure cookies — run `manage.py check --deploy`.
- **Naive datetimes.** With `USE_TZ=True`, use `timezone.now()`; `datetime.now()` breaks comparisons.
