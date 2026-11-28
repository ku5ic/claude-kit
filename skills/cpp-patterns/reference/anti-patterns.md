# Anti-patterns

Severity rubric: `skills/report-format`. R, C, E, ES, F, SF, and CP ids are the C++ Core Guidelines'; ids ending in -CPP are the SEI CERT C++ Coding Standard's.

## An owning raw pointer, or `new` and `delete` called directly

`warning`. R.3 says a raw pointer is non-owning, and R.11 to avoid calling `new` and `delete`. R.20: own through `std::unique_ptr` or `std::shared_ptr`. R.10: avoid `malloc` and `free`.

## Memory used after it's freed, or freed the wrong way

`failure`. MEM50-CPP and MEM51-CPP. MEM56-CPP: never store a pointer a smart pointer already owns in an unrelated one.

## A `shared_ptr` cycle

`warning`. R.24: break it with `std::weak_ptr`.

## A polymorphic base without a virtual destructor

`failure`. C.35: a base class destructor is public and virtual, or protected and non-virtual. OOP52-CPP: don't delete a polymorphic object without a virtual destructor.

## Some special members defined and not the rest

`warning`. C.21: define or `=delete` all of copy, move, and destructor, or none. C.20: define none when you can.

## An exception out of a destructor

`failure`. C.36, E.16, and DCL57-CPP.

## A moved-from object read for its value

`warning`. EXP63-CPP. ES.56: write `std::move` only to move an object to another scope.

## A reference or pointer to a local returned, or an object used outside its lifetime

`failure`. F.43, EXP54-CPP, and EXP61-CPP for a lambda that outlives what it captured by reference.

## An iterator, pointer, or reference into a container used after the container changed

`failure`. CTR51-CPP.

## An object left uninitialized

`warning`. ES.20 and EXP53-CPP.

## A narrowing conversion, a C-style cast, or a cast that drops `const`

`warning`. ES.46, ES.48 and ES.49 (a named cast when one is needed), and ES.50.

## `memset` or `memcpy` on an object with constructors

`warning`. C.90 and OOP57-CPP.

## `using namespace` at global scope in a header

`warning`. SF.7.

## A macro for code, a constant, or a function

`warning`. ES.30 and ES.31.

## Shared data written from threads without synchronization

`failure`. CP.2. CON52-CPP covers bit-fields.
