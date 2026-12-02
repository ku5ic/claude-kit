# Practices

From Docker's build best practices and the Dockerfile reference.

## A `.dockerignore` at the root of the build context

`info`. Kit choice. It names secrets and dependency directories outright, rather than only the files the build doesn't read: `.git`, `.github`, `.env` and `.env.*`, `*.pem`, `*.key`, `*.crt`, `secrets/`, `node_modules`, `.venv` and `venv`, `__pycache__`, and test fixtures. A file beside the Dockerfile works only named `<Dockerfile name>.dockerignore`, and `*.md` matches the root only; `**/*.md` matches every directory.
