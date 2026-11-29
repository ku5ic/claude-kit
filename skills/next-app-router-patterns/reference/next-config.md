# next.config.*

## `cacheComponents: true` without `partialPrefetching`

`warning`. Leaving `partialPrefetching` unset logs a warning, and the docs set it alongside `cacheComponents`. With the flag off, the previous caching model applies (`practices.md`).

## `images.domains`

`warning`. It's deprecated on 16. Use `images.remotePatterns`, which allows only the listed external paths and answers 400 for any other.

## `images.localPatterns` with no `search`

`warning`. Omitting `search` allows every query string, so attackers can make the optimizer process URLs you didn't intend. List the allowed query parameters.

## `images.dangerouslyAllowLocalIP: true`

`failure`. 16 blocks optimizing images from local IPs by default, against server-side request forgery. Enable it only knowing the SSRF risk.

## `experimental.optimizePackageImports`

`info`. It rewrites barrel imports of listed packages, and Next.js already does so for `date-fns`, `lodash-es`, `lucide-react`, `react-icons`, `@mui/icons-material`, and `@heroicons/react`, among others. Add a package with many exports that isn't on that list.

## `experimental.taint: true`

`info`. The taint API stops a marked object or value from reaching a Client Component, and needs this flag. It's an extra layer. Filter the data in the Data Access Layer too.
