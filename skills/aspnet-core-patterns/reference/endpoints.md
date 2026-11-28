# Endpoints

| Since | Use                                                                                                      | In place of                                                      |
| ----- | -------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------- |
| 6     | `WebApplication.CreateBuilder` in `Program.cs`                                                           | a `Startup` class                                                |
| 7     | `TypedResults`, and `Results<T1, T2>` for an endpoint with more than one result type                     |                                                                  |
| 7     | Route groups, `MapGroup`                                                                                 |                                                                  |
| 7     | `IProblemDetailsService` for error responses                                                             |                                                                  |
| 8     | `IExceptionHandler`, registered with `AddExceptionHandler<T>`                                            |                                                                  |
| 9     | Built-in OpenAPI, `AddOpenApi` and `MapOpenApi`                                                          | Swashbuckle, removed from the web API template                   |
| 9     | `MapStaticAssets`, typically a drop-in replacement                                                       | `UseStaticFiles`, kept for files from disk or embedded resources |
| 10    | Minimal API validation, `AddValidation()`, which answers 400. `DisableValidation()` opts an endpoint out |                                                                  |
| 11    | Async validation for minimal APIs                                                                        |                                                                  |

- The template maps OpenAPI only inside an `IsDevelopment()` check, which the docs say keeps sensitive information from being exposed.
- OpenAPI 3.1 is the default since 10. 11 moves to `Microsoft.OpenApi` 3.x, and `OpenApiVersion` defaults to 3.2.
- A minimal API that accepts form data validates its antiforgery token by default.
