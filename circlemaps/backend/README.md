# CircleMaps Backend

## Requirements

- Go 1.23 or later
- PostgreSQL with PostGIS (Supabase PostgreSQL is supported)

## Setup and run

The `go.mod` file is already initialized. If you are creating this module from scratch, initialize it with the first command. Then run the remaining commands from the `backend` directory:

```powershell
go mod init github.com/circlemaps/backend
go mod tidy
Copy-Item .env.example .env
```

When using the existing files, skip `go mod init` and run `go mod tidy` directly.

Set `DATABASE_URL` to the Supabase connection string and replace `JWT_SECRET` with a random secret of at least 32 characters. Run `schema.sql` in the Supabase SQL Editor before starting the API.

Set `AI_PROVIDER=gemini` or `AI_PROVIDER=9router` to choose the provider used for chat and image scans. Gemini remains the default and uses `GEMINI_API_KEY` and optional `GEMINI_MODEL` (default `gemini-3.8-flash`). 9Router uses `NINEROUTER_API_KEY`, `NINEROUTER_MODEL`, and optional `NINEROUTER_BASE_URL` (default `https://9router.com/v1`). Copy a model ID available in your 9Router account into `NINEROUTER_MODEL`; image scanning requires a model that accepts image input. Both providers receive the chat context of preferences, impact totals, and nearby locations. If the selected provider is unavailable, chat responds using the local CircleMaps context fallback.

AI Circle Assistant conversations are saved per user in `ai_chat_messages`. Run the migration in `migrations/20261119_create_ai_chat_messages.sql` against the existing Supabase database, or apply the updated `schema.sql` to a new database. The API uses up to the latest 10 saved messages for Gemini context and exposes authenticated history read and delete endpoints.

Install the Swagger generator and generate the API specification:

```powershell
go install github.com/swaggo/swag/cmd/swag@v1.16.4
swag init -g cmd/api/main.go --parseInternal
```

Start the API:

```powershell
go run ./cmd/api
```

The API listens on port `8080` by default. Swagger UI is available at `http://localhost:8080/swagger/index.html`.

Activity records award 10 circular points. Scan photos can be submitted as an `image`/`image_base64` data URL or a base64 value plus `mime_type` in JSON, or as an `image` file in multipart form data; `description` and `item_condition` are accepted as condition text. The browser compresses scan photos to JPEG with a maximum side of 640 pixels and quality 0.7. Images are analyzed with Gemini using `GEMINI_API_KEY` and are not retained in the scan record. Scan uses `temperature: 0.2` and a low thinking level, with a 30-second timeout per request and at most one retry. If Gemini fails for any reason, a sufficiently clear user description provides a smart fallback recommendation: repairable damage prioritizes Repair, severe damage prioritizes Recycle, reusable goods and books prioritize Donate, and Sell requires strong resale evidence. If the description is not sufficient to classify the item, the API returns an explicit error rather than a default recommendation.

