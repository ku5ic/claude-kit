# Upgrades

| Since | Change | Do instead |
| --- | --- | --- |
| Werkzeug 3.1.9 | `application/x-www-form-urlencoded` data is limited only by `max_content_length`, no longer by `max_form_memory_size` | Set `MAX_CONTENT_LENGTH` |
| Werkzeug 3.1.4 | `safe_join`, and so `send_from_directory`, rejects Windows device names, with more forms blocked through 3.1.9 | Werkzeug 3.1.9 or later on a Windows host |
| Flask 3.1.3 | Reading session keys with `in` or `len` marks the session accessed, so `Vary: Cookie` is set | Flask 3.1.3 or later |
| Flask 3.1.1 | `SECRET_KEY_FALLBACKS` tried signing keys in the wrong order | Flask 3.1.1 or later before using fallbacks |
| Flask 3.1.0 | Python 3.8 is dropped, and Werkzeug 3.1, ItsDangerous 2.2, and Blinker 1.9 are the minimums | Python 3.9 or later |
| Werkzeug 3.1.0 | `max_form_memory_size` defaults to 500kB instead of unlimited; Flask adds `MAX_FORM_MEMORY_SIZE` and `MAX_FORM_PARTS` (1,000) | Raise them for a form that needs more |
| Flask 3.1.0 | Setting `SERVER_NAME` no longer restricts requests to that domain | `TRUSTED_HOSTS` to restrict the `Host` header |
| Flask 3.1.0 | A file passed with `-e` takes precedence over `.env` and `.flaskenv` | Expect the `-e` file's values to win |
| Flask 2.3.0 | `JSON_AS_ASCII`, `JSON_SORT_KEYS`, `JSONIFY_MIMETYPE`, and `JSONIFY_PRETTYPRINT_REGULAR`, and `app.json_encoder` and `json_decoder`, are removed and silently ignored | Set attributes on the `app.json` provider |
| Flask 2.3.0 | `FLASK_ENV`, the `ENV` config key, and `app.env` are removed | `flask run --debug` |
