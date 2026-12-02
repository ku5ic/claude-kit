# Anti-patterns

Severity levels: the report-format skill.

Contents: permissions, querysets, serializers, authentication, throttling, filtering, and views.

## A write endpoint with no `permission_classes` and no `DEFAULT_PERMISSION_CLASSES`

`failure`. The default policy is `AllowAny`, unrestricted access. Set `permission_classes` on the view, or a safe global default.

## `has_object_permission` relied on to guard creation

`failure`. Object permissions aren't applied when creating objects. Restrict creation in the serializer, or in the viewset's `perform_create()`.

## Object permissions relied on to hide rows in a list

`failure`. Generic views don't apply object permissions to each instance of a list. Filter the list in `get_queryset()`.

## `Order.objects.filter(**request.query_params.dict())`

`failure`. Kit choice. Raw client input becomes ORM keyword arguments; filter through `django-filter` or an explicit `get_queryset()`.

## A list endpoint with no pagination

`failure`. `DEFAULT_PAGINATION_CLASS` and `PAGE_SIZE` are both `None` by default, so a list returns every row. Set both.

## `PAGE_SIZE` with no `DEFAULT_PAGINATION_CLASS`

`warning`. The page size does nothing until a pagination class is set.

Enforced by: Django's check framework, `rest_framework.W001`, on by default.

## `fields = "__all__"` on a `ModelSerializer`

`warning`. A field added to the model is serialized at once; the docs strongly recommend listing `fields`, so data isn't exposed by accident.

## `self.queryset` iterated in a view method

`warning`. The `queryset` attribute is evaluated once and its results cached across requests. Call `self.get_queryset()`.

## A `SerializerMethodField` or nested serializer that queries per item

`warning`. DRF doesn't add `select_related` or `prefetch_related`; on a list endpoint each item queries again. Prefetch every nested level in `get_queryset()`.

## `validate()` that assumes every field is present

`warning`. On a partial update (`PATCH`), `validate()` gets only the fields in the request. Handle missing ones.

## A `UniqueTogetherValidator` over a field the client may omit

`warning`. It treats every field it covers as required, unless the field has a default. Exclude the validator and check in `validate()` or the view.

## `TokenAuthentication` or `BasicAuthentication` over plain HTTP

`failure`. Either one in production needs the API served only over HTTPS.

## `obtain_auth_token` left unthrottled

`warning`. It has no permissions or throttling by default. Give it a `ScopedRateThrottle` scope with a tight rate, such as `"5/minute"`; DRF's throttling is a policy tool, not a defense against brute force.

## IP throttling behind a proxy with `NUM_PROXIES` unset

`warning`. With `NUM_PROXIES` unset, the throttle keys on `X-Forwarded-For` when present, which a client can spoof. Set `NUM_PROXIES` to the proxies in front of the app.

## `OrderingFilter` with no `ordering_fields`

`warning`. Clients can then order on any readable serializer field, such as a password hash. Declare `ordering_fields`.

## `search_fields = ["$name"]` for untrusted clients

`warning`. A regex search lets a crafted pattern burn CPU. Use the default contains search for untrusted clients.

## `OrderViewSet.as_view({"post": "ship"})` for an `@action`

`warning`. It bypasses the router and can drop the action's `permission_classes`. Route actions through a router.

## `get_serializer_class()` branching on `self.request.method`

`warning`. The browsable API calls it with the method overridden while rendering forms. Branch on `self.action`.

## `force_authenticate(user=user)` reused across tests

`warning`. It sets `request.user` to the in-memory instance; call `user.refresh_from_db()` between tests that change it.
