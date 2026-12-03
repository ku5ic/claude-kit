# Jobs

Traps and Practices for files in `app/Jobs/`.

## `public function __construct(public Podcast $podcast)`

`info`. A queued job stores a model as its identifier and fetches it again when the job runs. Every relation loaded at dispatch is serialized too and restored in full, so call `withoutRelations()` on the model, or mark the property `#[WithoutRelations]`, when the job doesn't need them. Pass binary data through `base64_encode`.

## `implements ShouldBeUnique`, or the `WithoutOverlapping` middleware

`warning`. Both take a cache lock, so the cache driver must support locks, and every server must share one central cache. Uniqueness doesn't apply to jobs inside a batch.

## `public $timeout` on a job

`warning`. Timeouts need the PCNTL extension, and `--timeout` must stay several seconds shorter than the connection's `retry_after`, or the job may be processed twice.

## `public function failed(?Throwable $exception)`

`info`. Laravel builds a new instance of the job before calling `failed`, so property changes made in `handle` are gone.

## `$this->delete()` in a chained job

`warning`. Deleting the job doesn't stop the rest of the chain; the chain stops only when a job fails. Call `$this->fail()` to stop it.
