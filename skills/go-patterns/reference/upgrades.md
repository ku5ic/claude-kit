# Upgrades

| Since | Change | Do instead |
| --- | --- | --- |
| 1.27.5, 1.26.12 | Security fixes to `mime`, `mime/multipart`, and `net/http`, and in 1.27.5 to `encoding/json` | Build with 1.27.5 or later, or 1.26.12 or later on 1.26 |
| 1.27 | `tls.Config.Rand` is deprecated | `testing/cryptotest.SetGlobalRandom` for deterministic tests |
| 1.27 | Generic methods: a method may declare its own type parameters. Interface methods can't, and a generic method can't implement one | Keep interface methods non-generic |
| 1.27 | `encoding/json` runs on v2, so error text may differ. `GOEXPERIMENT=nojsonv2` restores v1 until the opt-out is removed | Don't match `encoding/json` error strings; plan off `nojsonv2` |
| 1.27 | New `uuid` package generates and parses UUIDs | The standard `uuid` package |
| 1.27 | `go test` runs vet's `stdversion`, which reports a symbol newer than the file's Go version | Raise the `go` directive, or keep to symbols its version has |
| 1.27 | The GODEBUG settings `gotypesalias`, `tlsunsafeekm`, `tlsrsakex`, `tls3des`, `tls10server`, `x509keypairleaf`, and `asynctimerchan` are removed, and an old value fails the `go` command | Delete them from `go.mod` and `//go:debug` lines |
| 1.26 | `new` takes an expression | `new(f())` in place of a temporary and `&v` |
| 1.26 | `errors.AsType` | `errors.AsType[*fs.PathError](err)` in place of `errors.As` with a target variable |
| 1.26 | `go fix` applies modernizers, only in files whose Go version allows each fix | Run `go fix` each time the toolchain is updated |
| 1.26 | `T.ArtifactDir`, `B.ArtifactDir`, `F.ArtifactDir` | Write test output files there, not beside the test source |
| 1.26 | `httputil.ReverseProxy.Director` is deprecated as fundamentally unsafe | `ReverseProxy.Rewrite` |
| 1.26 | PKCS #1 v1.5 encryption padding is deprecated | OAEP, such as `rsa.EncryptOAEPWithOptions` |
| 1.26 | The random parameter is ignored in `GenerateKey` of `crypto/dsa`, `crypto/ecdh`, `crypto/ecdsa`, and `crypto/rsa`; `crypto/dsa.Sign`; `crypto/rsa`'s `GenerateMultiPrimeKey` and `EncryptPKCS1v15`; `crypto/ecdsa`'s `Sign`, `SignASN1`, and `PrivateKey.Sign`; and `crypto/rand.Prime` | `testing/cryptotest.SetGlobalRandom` for deterministic test output |
| 1.26 | `url.Parse` rejects a colon in the host, such as `http://::1/` | `urlstrictcolons=0` reverts |
| 1.26 | `ServeMux` trailing-slash redirects answer 307, not 301 | Update tests that expect 301 |
| 1.26 | `go mod init` writes `go 1.(N-1).0` | Raise the directive to use the newest features |
| 1.25 | `sync.WaitGroup.Go` | `wg.Go(func() { ... })` in place of `wg.Add(1)` and `defer wg.Done()` |
| 1.25 | `testing/synctest` is generally available, with `Test` and `Wait` | Test timeouts and timers on its fake clock |
| 1.25 | `GOMAXPROCS` follows Linux cgroup CPU limits and updates periodically | `containermaxprocs=0` and `updatemaxprocs=0` turn it off |
| 1.25 | `http.CrossOriginProtection` | CSRF protection from `net/http` |
| 1.24 | Generic type aliases | Type parameters on an alias declaration |
| 1.24 | `tool` directives in `go.mod` | `go get -tool` and `go tool <name>` |
| 1.24 | `T.Context` and `B.Context`, canceled just before Cleanup-registered functions run | `t.Context()` in place of `context.Background()` in a test |
| 1.24 | `B.Loop` | `for b.Loop() { ... }` in a benchmark |
| 1.24 | `T.Chdir` and `B.Chdir` | In place of `os.Chdir` in a test |
| 1.24 | `crypto/rand.Read` never fails, and crashes the program on an error | No error branch after it |
| 1.24 | RSA keys under 1024 bits return an error | Keys of 1024 bits or more; `rsa1024min=0` reverts |
| 1.24 | `math/rand`'s top-level `Seed` is a no-op | A local generator for a fixed sequence; `randseednop=0` reverts |
| 1.24 | `os.Root` and `os.OpenRoot` confine paths to a directory | Open a user-named file through an `os.Root` |
| 1.24 | `runtime.AddCleanup` | Prefer it over `runtime.SetFinalizer` |
| 1.24 | `encoding/json` `omitzero` tag option, using `IsZero()` when present | `omitzero` for a field whose type has `IsZero` |
| 1.24 | Vet `printf` reports `fmt.Printf(s)` with a non-constant format and no other arguments, from language version 1.24 | `fmt.Printf("%s", s)`, or `fmt.Print(s)` |
| 1.24 | `NewOFB`, `NewCFBEncrypter`, and `NewCFBDecrypter` in `crypto/cipher` are deprecated | An AEAD, such as `cipher.NewGCMWithRandomNonce` |
| 1.24 | `x509sha1` is removed, so SHA-1 certificate signatures no longer verify | Replace SHA-1-signed certificates |
| 1.23 | Range over iterator functions, with `iter`, `slices.All`, `maps.Keys`, `slices.Collect`, and `slices.Sorted` | Iterators in place of building a slice to loop over |
| 1.23 | `Timer` and `Ticker` channels are unbuffered and collectable without `Stop`, when the main module's `go` line is 1.23 or later. From 1.27 always | Don't read `len` or `cap` of a timer channel |
| 1.23 | `godebug` directive in `go.mod` and `go.work` | Set the module's GODEBUG values there |
| 1.22 | Each loop iteration gets new variables. Below 1.22, a closure or goroutine shares one | Drop `v := v` copies at 1.22+; keep them below |
| 1.22 | `for i := range 10` ranges over an integer | In place of a three-clause loop to `n` |
| 1.22 | `ServeMux` patterns take a method and wildcards: `"POST /items/{id}"`, `r.PathValue("id")`, `{path...}`, `{$}`. `httpmuxgo121=1` restores the old matching | Method and wildcard patterns in place of hand parsing |
| 1.22 | `math/rand/v2`: `IntN`, a generic `N`, no `Read`, and a global generator that's always randomly seeded | `math/rand/v2` in new code |
| 1.22 | `slices.Delete`, `DeleteFunc`, `Compact`, `CompactFunc`, and `Replace` zero the freed tail | Don't read past the returned length |
| 1.22 | `crypto/tls` servers default to TLS 1.2 or later | `tls10server=1` reverts, below 1.27 |
| 1.22 | `reflect.PtrTo` is deprecated | `reflect.PointerTo` |
| 1.22 | `sql.Null[T]` | In place of a type-specific `sql.Null*` |
| 1.21 | `panic(nil)` makes `recover` return a `*runtime.PanicNilError`, except in a module whose `go` line is 1.20 or lower, where `recover` returns nil | Raise the directive to 1.21 or later |
