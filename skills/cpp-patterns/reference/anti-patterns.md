# Anti-patterns

Severity rubric: `skills/report-format`. R, C, E, ES, F, SF, SL, and CP ids are the C++ Core Guidelines'; ids ending in -CPP are the SEI CERT C++ Coding Standard's.

Contents: ownership (`new`, `malloc`, frees, `shared_ptr`), classes (destructors, special members, virtual calls, slicing), lifetimes (moves, dangling references, views, range-for, iterators, `optional`), conversions (uninitialized, narrowing, casts, punning, `memset`), headers and macros, functions (`rand`, falling off the end, strings from null, `setjmp`), and threads (races, `volatile`, locks, waits, `std::thread`, `vector<bool>`).

## `new T` and `delete p` in application code, or an owning `T*`

`warning`. R.11: avoid calling `new` and `delete` explicitly. R.3: a raw pointer is non-owning. R.20: own through `std::unique_ptr` or `std::shared_ptr`, which prevent leaks.

Enforced by: clang-tidy `cppcoreguidelines-owning-memory` and `modernize-make-unique`, off by default.

## `malloc` and `free` for C++ objects

`warning`. R.10: they don't run constructors and destructors, and don't mix with `new` and `delete`.

Enforced by: clang-tidy `cppcoreguidelines-no-malloc`, off by default.

## `std::shared_ptr<T>(p)` where another `shared_ptr` already owns `p`

`failure`. MEM56-CPP: a second `shared_ptr` built from the owned raw pointer is undefined behavior. Copy the existing `shared_ptr`.

## A `shared_ptr` cycle

`warning`. R.24: the use count of a cycle never reaches zero, so it leaks. Break it with `std::weak_ptr`.

## A pointer or reference taken from an aliased smart pointer and passed on

`warning`. R.37: it's the top cause of lost reference counts and dangling pointers.

## A polymorphic base without a virtual destructor

`failure`. C.35: a base class destructor is public and virtual, or protected and non-virtual. OOP52-CPP: deleting through a base without a virtual destructor is undefined behavior.

Enforced by: GCC `-Wdelete-non-virtual-dtor`, off by default, in `-Wall`, and `-Wnon-virtual-dtor`, off by default; clang-tidy `cppcoreguidelines-virtual-class-destructor`, off by default; Clang Static Analyzer `alpha.cplusplus.DeleteWithNonVirtualDtor`, off by default.

## Some of copy, move, and destructor defined and not the rest

`warning`. C.21: define or `=delete` all of them, or none, as C.20 prefers. Their semantics are closely related.

Enforced by: clang-tidy `cppcoreguidelines-special-member-functions`, off by default.

## A destructor that throws

`failure`. C.36, E.16, and DCL57-CPP: destructors run during stack unwinding, and a destructor must not fail. C.37: make it `noexcept`.

Enforced by: clang-tidy `bugprone-exception-escape`, off by default.

## A virtual function called from a constructor or destructor

`warning`. C.82 and OOP50-CPP: the call resolves to the class under construction, not a derived override.

## `catch (Base e)`, or a derived object copied into a base

`warning`. E.15, ERR61-CPP, and OOP51-CPP: by value, the derived part is sliced off. Catch by reference.

## `[=]` in a member function

`warning`. `[=]` captures `this` by reference, not the object by copy, and that implicit capture is deprecated from C++20. Write `[=, this]`.

## A lambda that captures by reference and outlives the scope

`failure`. EXP61-CPP and F.53: a lambda that's stored, returned, or passed to another thread must not capture locals by reference.

## `for (auto& x : make().items())` below C++23

`failure`. The temporary `make()` returns is destroyed before the loop body runs, which is undefined behavior. C++23 extends its life, but not through a by-value parameter.

## An iterator, pointer, or reference into a container used after the container changed

`failure`. CTR51-CPP: a `vector` insertion that reallocates invalidates all of them, and an erase those at or after the erased element.

Enforced by: Clang Static Analyzer `alpha.cplusplus.InvalidatedIterator`, off by default.

## `v[i]` with an index nothing checked

`failure`. CTR50-CPP: guarantee indices and iterators are in range. An out-of-range `operator[]` is undefined behavior, unless the library is hardened.

## `*opt` or `opt->` on an empty `std::optional`

`failure`. It's undefined behavior. `value()` throws `std::bad_optional_access` instead.

## An object left uninitialized

`warning`. ES.20 and EXP53-CPP: reading it is undefined behavior.

Enforced by: GCC `-Wuninitialized`, off by default, in `-Wall`; clang-tidy `cppcoreguidelines-init-variables` and `cppcoreguidelines-pro-type-member-init`, off by default; MSVC `/sdl`, which makes C4700 and C4703 errors, off by default.

## `(T)x`, or a `const_cast` that drops `const`

`warning`. ES.48 and ES.49: avoid casts, and use a named cast when one is needed. ES.50: casting away `const` makes a lie of it.

Enforced by: clang-tidy `cppcoreguidelines-pro-type-cstyle-cast` and `cppcoreguidelines-pro-type-const-cast`, off by default; GCC `-Wold-style-cast`, off by default.

## A `union` for type punning

`failure`. C.183: reading a member other than the one last written is undefined behavior. Use `std::bit_cast` for trivially copyable types of the same size.

## `f(i++, i)`, or another expression whose result depends on evaluation order

`warning`. EXP50-CPP: don't depend on the order of evaluation for side effects.

## `delete p` where `p` points to an incomplete class

`failure`. EXP57-CPP. It can be undefined behavior, and C++26 makes it ill-formed.

## `using namespace` at global scope in a header

`warning`. SF.7: it takes away an includer's ability to disambiguate.

Enforced by: clang-tidy `google-global-names-in-headers`, off by default.

## An unnamed namespace in a header

`warning`. DCL59-CPP: each translation unit that includes it gets its own distinct namespace, so nothing in it is shared between them.

## A declaration added to namespace `std`

`warning`. SL.3 and DCL58-CPP: it can change the meaning of conforming code.

## A macro for code, a constant, or a function

`warning`. ES.30 and ES.31: macros are a major source of bugs. Use `constexpr` and functions.

Enforced by: clang-tidy `cppcoreguidelines-macro-usage`, off by default.

## `std::rand()`

`warning`. MSC50-CPP: not for generating pseudorandom numbers. Use a `<random>` engine.

Enforced by: clang-tidy `cert-msc50-cpp`, off by default.

## `std::string s(p)` where `p` can be null

`failure`. STR51-CPP: don't create a `std::string` from a null pointer.

## `setjmp` and `longjmp`

`warning`. ERR52-CPP: a `longjmp` that skips a non-trivial destructor is undefined behavior. Throw an exception.

## Shared data written from threads without synchronization

`failure`. CP.2: with a data race, nothing is guaranteed to work. CON52-CPP: writing one bit-field can touch its neighbors.

Enforced by: ThreadSanitizer `-fsanitize=thread`, off by default.

## `volatile` for synchronization

`failure`. CP.8: `volatile` gives no atomicity and no synchronization between threads. Use `std::atomic` or a mutex.

## `m.lock()` and `m.unlock()` called directly

`warning`. CP.20 and CON51-CPP: an exception or early return leaves the mutex locked. Use `std::scoped_lock` or `std::unique_lock`, and CP.21: `std::scoped_lock` for several mutexes at once.

## `std::lock_guard<std::mutex>{m};` with no name

`failure`. CP.44: an unnamed guard is a temporary, so the lock releases at the semicolon.

## `cv.wait(lock)` with no predicate

`failure`. CP.42 and CON54-CPP: a wait without a condition can miss a wakeup or wake to no work. Use `cv.wait(lock, pred)`.

## A joinable `std::thread` destroyed

`failure`. Its destructor calls `std::terminate`. Join it, or use `std::jthread`, which joins on destruction. CP.26: don't `detach()` a thread.

## `std::vector<bool>` elements written from several threads

`warning`. Different elements aren't guaranteed safe to modify concurrently, and `operator[]` returns a proxy, not a `bool&`.
