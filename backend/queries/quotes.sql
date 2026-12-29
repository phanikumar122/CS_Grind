-- name: GetQuoteByDayOfYear :one
SELECT quote, author
FROM motivational_quotes
WHERE day_of_year = $1;

-- name: UpsertQuote :exec
INSERT INTO motivational_quotes (day_of_year, quote, author)
VALUES ($1, $2, $3)
ON CONFLICT (day_of_year) DO UPDATE SET
    quote = EXCLUDED.quote,
    author = EXCLUDED.author,
    updated_at = now();

-- name: CountQuotes :one
SELECT count(*) FROM motivational_quotes;
