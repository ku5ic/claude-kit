# Practices

From the DRF, simplejwt, and django-filter docs; the kit's own choices are marked.

## A nested serializer one level deep

`info`. Kit choice. Nest no deeper than the client reads, since each level adds a relation to prefetch.

## `ProductCreateSerializer` and `ProductReadSerializer`

`info`. Kit choice. When the write shape differs much from the read shape, use two serializers, not one juggling `read_only` and `write_only`.

## `GenericViewSet` with only the mixins you need

`info`. Kit choice. `ModelViewSet` exposes all six actions, list, retrieve, create, update, partial update, and destroy; use it only when all six are safe as they are, else compose `GenericViewSet` with mixins such as `CreateModelMixin` and `ListModelMixin`.

## `router.register("orders", OrderViewSet)`

`info`. Kit choice. Register viewsets with a router, not hand-written URL patterns. A viewset with only `get_queryset()` needs an explicit `basename`. `DefaultRouter` adds an API root view.

## DRF tokens or JWT

`info`. Kit choice. DRF tokens for simplicity and easy revocation, JWT for stateless horizontal scaling or cross-service authentication.

## `URLPathVersioning` or `NamespaceVersioning`

`info`. Kit choice. Pick one of these two.

## `BrowsableAPIRenderer` in production

`info`. Kit choice. Unless the API explorer is meant to be public, drop it from `DEFAULT_RENDERER_CLASSES` in production settings.
