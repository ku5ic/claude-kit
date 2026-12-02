# Practices

From the FastAPI and Pydantic docs; the kit's own choices are marked.

## `status_code=status.HTTP_201_CREATED`

`info`. Kit choice. A `fastapi.status` constant for every status code, on the decorator and in `HTTPException`, never a bare integer.
