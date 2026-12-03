# Practices

From the DRF, simplejwt, and django-filter docs; the kit's own choices are marked.

Contents: serializers, viewsets and routers, permissions, authentication, throttling, pagination, filtering, versioning, and schemas.

## `fields = ["id", "name", "price"]` in `Meta`

`info`. Every `ModelSerializer` declares `fields` or `exclude`; with neither, reading its fields raises `AssertionError`.

## `def validate_price(self, value):` and `def validate(self, data):`

`info`. A field validator gets one value after the field's own validation and returns it; `validate()` runs after every field passes and gets the whole data dict. Both raise `serializers.ValidationError`.

## `product = ProductSerializer(read_only=True)`

`info`. Nest a serializer read-only for representation. A writable nested serializer needs explicit `.create()` and `.update()`, since the defaults don't write nested data.

## A nested serializer one level deep

`info`. Kit choice. Nest no deeper than the client reads, since each level adds a relation to prefetch.

## `ProductCreateSerializer` and `ProductReadSerializer`

`info`. Kit choice. When the write shape differs much from the read shape, use two serializers, not one juggling `read_only` and `write_only`.

## `owner = serializers.HiddenField(default=serializers.CurrentUserDefault())`

`info`. Set a field from the request user without exposing it; the serializer needs `request` in its context. Or pass it at save time, `serializer.save(owner=request.user)`.

## `get_<field>` on a `SerializerMethodField`

`info`. A computed read-only field calls `get_<field_name>(self, obj)`.

## `GenericViewSet` with only the mixins you need

`info`. Kit choice. `ModelViewSet` exposes all six actions, list, retrieve, create, update, partial update, and destroy; use it only when all six are safe as they are, else compose `GenericViewSet` with mixins such as `CreateModelMixin` and `ListModelMixin`.

## `@action(detail=True, methods=["post"], permission_classes=[IsAuthenticated])`

`info`. `detail=True` acts on one object and adds its `pk` to the URL; `detail=False` acts on the collection. An action can override `permission_classes`, `serializer_class`, and `filter_backends`.

## `router.register("orders", OrderViewSet)`

`info`. Kit choice. Register viewsets with a router, not hand-written URL patterns. A viewset with only `get_queryset()` needs an explicit `basename`. `DefaultRouter` adds an API root view.

## `get_queryset()` and `get_serializer_class()` keyed on `self.action`

`info`. Vary the queryset by user, as in `Order.objects.filter(user=self.request.user)`, and the serializer by action.

## `"DEFAULT_PERMISSION_CLASSES": ["rest_framework.permissions.IsAuthenticated"]`

`info`. A safe global default, loosened per view. A view's `permission_classes` replaces the global list rather than adding to it, and all classes in a list must pass.

## `IsAuthenticated` or `IsAuthenticatedOrReadOnly`

`info`. `IsAuthenticated` requires a user for every method; `IsAuthenticatedOrReadOnly` leaves `GET`, `HEAD`, and `OPTIONS` open.

## `has_object_permission(self, request, view, obj)`

`info`. It runs only after `has_permission` passes. Generic views call it through `get_object()`; a custom view calls `self.check_object_permissions(request, obj)` itself. An owner-or-read-only check returns `True` when `request.method in permissions.SAFE_METHODS`, and `obj.owner == request.user` otherwise.

## `permission_classes = [IsAuthenticated | ReadOnly]`

`info`. Permission classes compose with `&`, `|`, and `~`.

## `"DEFAULT_AUTHENTICATION_CLASSES"` with the scheme the client needs

`info`. `TokenAuthentication` suits native desktop and mobile clients, sending `Authorization: Token <key>`; `manage.py drf_create_token <username>` makes one. `SessionAuthentication` suits AJAX clients in the same session as the site, and unsafe methods need a CSRF token. `BasicAuthentication` is generally only for testing.

## `rest_framework_simplejwt.authentication.JWTAuthentication`

`info`. DRF has no built-in JWT; its docs name djangorestframework-simplejwt. Access tokens last 5 minutes and refresh tokens 1 day by default, and the blacklist app tracks refresh tokens. The default `JWTAuthentication` still loads the user from the database; `JWTStatelessUserAuthentication` doesn't.

## `"SIGNING_KEY"` independent of `SECRET_KEY`

`info`. simplejwt signs with Django's `SECRET_KEY` by default, and its docs recommend an independent key.

## DRF tokens or JWT

`info`. Kit choice. DRF tokens for simplicity and easy revocation, JWT for stateless horizontal scaling or cross-service authentication.

## `"DEFAULT_THROTTLE_RATES": {"anon": "100/day", "user": "1000/day"}`

`info`. `AnonRateThrottle` keys on IP, and `UserRateThrottle` on the user, falling back to IP. Rates take `s`, `m`, `h`, or `d`. `ScopedRateThrottle` gives a view its own `throttle_scope`, and `throttle_classes` overrides per view or `@action`. Throttles use Django's cache, so configure one.

## `"DEFAULT_PAGINATION_CLASS": "rest_framework.pagination.PageNumberPagination"` with `"PAGE_SIZE": 20`

`info`. `PageNumberPagination` takes `?page=2`; `LimitOffsetPagination` takes `?limit=20&offset=40`. `CursorPagination` gives no random access and needs a unique, unchanging ordering, `-created` by default. Override `pagination_class` per viewset.

## `filterset_fields = ["category", "is_active"]` with `DjangoFilterBackend`

`info`. Add `django_filters` to `INSTALLED_APPS` and the backend to `DEFAULT_FILTER_BACKENDS`. Complex filters go in a `FilterSet` set as `filterset_class`, never together with `filterset_fields`.

## `search_fields` and `ordering_fields`

`info`. `SearchFilter` serves `?search=` over `search_fields`, case-insensitive contains by default. `OrderingFilter` serves `?ordering=-price` over `ordering_fields`, with `ordering` as the default order.

## `"DEFAULT_VERSIONING_CLASS"` with `ALLOWED_VERSIONS`

`info`. The docs call accept-header versioning best practice, `URLPathVersioning` suited to small ad-hoc projects, and `NamespaceVersioning` easier for larger ones; `HostNameVersioning` is awkward in debug mode. Set `ALLOWED_VERSIONS`: an unknown version is a 404, or a 406 under `AcceptHeaderVersioning`. Branch on `request.version`, which is `None` without versioning.

## `URLPathVersioning` or `NamespaceVersioning`

`info`. Kit choice. Pick one of these two.

## `BrowsableAPIRenderer` in production

`info`. Kit choice. Unless the API explorer is meant to be public, drop it from `DEFAULT_RENDERER_CLASSES` in production settings.

## drf-spectacular for OpenAPI

`info`. DRF's built-in OpenAPI schema generation is deprecated; the docs recommend drf-spectacular.
