# 3. Understandable

- 3.2.6 Consistent Help (A), new in 2.2: help mechanisms sit in a consistent location across pages.
- 3.3.7 Redundant Entry (A), new in 2.2: a process never asks for the same information twice.
- 3.3.8 Accessible Authentication (Minimum) (AA), new in 2.2: no cognitive function test without an alternative.
- 3.2.3 Consistent Navigation (AA): repeated navigation keeps a consistent order.
- 3.2.4 Consistent Identification (AA): components with the same function are labeled consistently.
- 3.3.1 Error Identification (A): errors are identified in text.
- 3.3.2 Labels or Instructions (A): controls have labels or instructions.
- 3.3.3 Error Suggestion (AA): suggestions are offered when known.
- 3.3.4 Error Prevention (AA): legal, financial, and data submissions are reversible, checkable, or confirmable.

## 3.3.7 Redundant Entry exceptions

- Exceptions, per the SC: re-entering the value is essential, it's required for the content's security, or the previously entered value is no longer valid.

## 3.3.8 Accessible Authentication (Minimum) implementations

A cognitive function test is a task that requires the user to remember, manipulate, or transcribe information, such as a password or a math puzzle. At AA, recognizing objects and identifying non-text content the user provided are excepted. Sufficient techniques, per the Understanding doc:

- Password manager autofill: never block paste or autofill, and expose `<input type="password" autocomplete="current-password">` correctly.
- A CAPTCHA other than object recognition is a cognitive function test. To meet 3.3.8, a page with one also offers at least one path without a cognitive test, such as an email login link, WebAuthn, or third-party login.
