# Testing

Traps and practices for test files.

## `unittest.TestCase` for a test that touches the database

`warning`. Such tests pass alone and fail in a suite. Use `django.test.TestCase`.

## `self.client.post(...)` to test a CSRF check

`warning`. The client skips CSRF checks by default, so a missing token passes. Use `Client(enforce_csrf_checks=True)`.

## `settings.X = ...` in a test

`warning`. Don't change `django.conf.settings` directly. Use `override_settings`, and don't copy settings into module-level constants.

## `select_for_update()` in a `TestCase`

`warning`. `TestCase` wraps each test in `atomic()`. Test it with `TransactionTestCase`.

## `cache.set(...)` in one test, read in another

`warning`. Caches aren't cleared between tests, and no separate test cache is used.

## `ALLOWED_HOSTS = ["*"]` in test settings

`info`. It hides the external-redirect error.

## `Model.objects.get(...)` at module import

`info`. The testing docs call import-time queries a bad idea.

## `@pytest.mark.django_db`

`info`. pytest-django (4.14.0), in the style `skills/test-patterns/reference/pytest.md` sets. A test that touches the database needs `@pytest.mark.django_db`; without it, access fails. `--reuse-db` keeps the test database but misses schema changes, so add `--create-db` after one. `--no-migrations` builds the schema from the models.

## `factory.django.DjangoModelFactory` and `baker.make()`

`info`. Factory Boy (3.3.3) factories subclass `factory.django.DjangoModelFactory`, with `factory.SubFactory` and `factory.Faker` declarations. model_bakery fills fields with random values: `baker.make("myapp.Order", total=100)`.

## `assert Model.objects.filter(x=1)` testing Django itself

`info`. Kit choice. `filter(x=1)` returning rows where `x=1` is a framework default: `skills/test-patterns/reference/coverage-and-skip.md`.
