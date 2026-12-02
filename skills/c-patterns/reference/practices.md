# Practices

From the OpenSSF compiler hardening guide for C and C++, and GCC's docs.

## The OpenSSF hardening flags, or `-fhardened`, in release builds

`info`. OpenSSF recommends `-D_FORTIFY_SOURCE=3` at `-O1` or higher, `-fstack-protector-strong`, `-fstack-clash-protection`, `-fcf-protection=full` on x86-64, `-ftrivial-auto-var-init=zero`, PIE, and `-Wl,-z,relro,-z,now`. GCC 14's `-fhardened` turns on that set on GNU/Linux.

## `-Werror=implicit -Werror=format-security -Werror=incompatible-pointer-types -Werror=int-conversion`

`info`. OpenSSF: treat obsolete C constructs as errors. They hold on compilers older than GCC 14, which made most of them errors by default.

## Sanitizers in test builds, never in release

`info`. OpenSSF: sanitizers cost too much in speed and memory for release builds and aren't a production hardening measure.
