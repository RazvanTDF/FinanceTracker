# Architecture

## The shape

The service is one Go program that answers JSON requests over HTTP on port
8080. It runs in a small Docker image as a normal user, not as root.

The code is split into a few parts:

- cmd/app/main.go starts the server, registers the routes and stops the
  server cleanly when the container is stopped.
- cmd/app has one file for each group of routes: transactions, rules,
  budgets and reports. These files only read the request, check it and write
  the answer.
- internal/money reads and writes amounts of money.
- internal/csvimport reads a CSV file and returns the good rows and the bad
  ones, each with its line number.
- internal/rules picks a category for a description.
- internal/report adds up one month of transactions.
- internal/store keeps transactions, rules and budgets in memory.
- internal/version gives the build details shown by /version.

When a request comes in, for example POST /transactions/import, the handler
reads the JSON body, gives the text to csvimport, and sends the good rows to
the store. The store saves the new ones and gives them the next ids. The
handler then answers with how many rows were imported and which were
rejected.

The routes are registered in one function, newMux, so the tests can send
requests to the same handlers without starting a real server.

## The data

For each transaction I keep an id, a date, an amount, a description and a
category. The store also keeps the list of rules, in the order the user sent
them, and one monthly limit per category. A mutex makes sure two requests at
the same time cannot break the data or get the same id. Ids start at 1.

Nothing is saved to disk, so all data is lost when the service stops.
POST /reset empties transactions, rules and budgets and starts the ids from 1
again.

## Three decisions

1. Amounts are stored as whole cents in an int64, so "-12.50" becomes -1250.
Adding whole numbers is always exact, so -0.10 plus -0.20 is always -0.30.
I did not use float64, because it cannot hold 0.10 exactly and the totals
would slowly drift. I also did not use a decimal library, because reading and
writing two decimals by hand is short and I understand all of it. If an
amount has more than two decimals, it is rounded half away from zero, as the
course asks.

2. The data is kept in memory and not in a database. The project does not ask
for data to survive a restart, and keeping it in memory makes /reset very
simple. I thought about SQLite, but it would mean an extra library, a table
schema and a file inside the container, and nothing in the project needs it.

3. Dates are kept as text in the form YYYY-MM-DD. They are checked when they
come in, so 2026-13-45 is refused, but they are stored as plain strings.
Dates written this way sort in the right order even as text, which is enough
for the date filters and the monthly report. The other option was Go's
time.Time, but that brings time zones into a problem that does not have any.

## Other choices

Importing the same file twice does not add the rows twice. A row counts as
already imported when a transaction with the same date, amount and
description is already saved. Bank exports have no id per row, so there is
nothing better to compare. Two identical coffees on the same day are both
kept: the second copy in a file is skipped only if the store already has two.
Skipped rows are listed in rejected with the id they match. Adding a
transaction by hand with POST /transactions is never checked, because typing
it twice is on purpose.

The category from the rules is worked out when transactions are read, not
when they are saved. So changing the rules also changes old transactions. A
category given by the user is never replaced.

A category is over budget only when it spent more than its limit. Spending
exactly the limit is not over.

## What is not built yet

- Saving data to disk, so it survives a restart.
- More than one currency or more than one user.
- If a bank changes the description of a row between two exports, the same
  transaction is not recognised as already imported.
