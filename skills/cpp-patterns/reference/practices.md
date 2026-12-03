# Practices

From the C++ Core Guidelines, the standard library vendors' hardening docs, and the OpenSSF compiler hardening guide.

## A resource owned by an object whose destructor releases it

`info`. R.1 and E.6: RAII avoids leaks and manual resource management.

## `std::make_unique<T>(..)` and `std::make_shared<T>(..)`

`info`. R.23 and R.22: a more concise statement of the construction. R.21: prefer `unique_ptr` unless ownership is shared.

Enforced by: clang-tidy `modernize-make-unique`, off by default.

## `T*` or `T&` parameters, not smart pointers, unless ownership moves

`info`. F.7 and R.30: passing a smart pointer transfers or shares ownership.

## `T` or `const T&` in, `T&` in-out, and a return value out

`info`. F.16, F.17, and F.20: the signature tells the caller what happens to each argument.

## `std::span<T>` parameters, not `T[]` or a pointer and a length

`info`. R.14: an array decays to a pointer and loses its size, which opens range errors.

## Move constructor and move assignment `noexcept`

`info`. C.66: a throwing move violates most people's reasonable assumptions.

## `explicit` on a single-argument constructor

`info`. C.46: it avoids unintended conversions.

## `enum class` over a plain `enum`

`info`. Enum.3: plain enums convert to `int` too readily.

## `nullptr`, not `0` or `NULL`

`info`. ES.47, for readability.

## `T x{v}`

`info`. ES.23: prefer the `{}`-initializer syntax.

## Library hardening in every build

`info`. libstdc++ `-D_GLIBCXX_ASSERTIONS`, libc++ `-D_LIBCPP_HARDENING_MODE=_LIBCPP_HARDENING_MODE_FAST`, and MSVC `_MSVC_STL_HARDENING=1` check preconditions such as an out-of-range `operator[]` at run time. OpenSSF lists the first two; libc++'s fast mode is meant for production and doesn't change the ABI.

## The OpenSSF hardening flags, or `-fhardened`, in release builds

`info`. OpenSSF recommends `-D_FORTIFY_SOURCE=3` at `-O1` or higher, `-fstack-protector-strong`, `-fstack-clash-protection`, `-fcf-protection=full` on x86-64, `-ftrivial-auto-var-init=zero`, PIE, and `-Wl,-z,relro,-z,now`. GCC 14's `-fhardened` turns on that set on GNU/Linux.
