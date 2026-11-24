/// The API's address. `make run` and `make apk` pass the project's dev-https address with
/// --dart-define, and a release build passes the production one.
const apiBaseUrl = String.fromEnvironment(
  'API_BASE_URL',
  defaultValue: 'https://runner.tail9f6fa3.ts.net:8114',
);

/// The requester's token. `make run` and `make apk` pass it from `.env` with
/// --dart-define=API_TOKEN. The API refuses every request without it.
const apiToken = String.fromEnvironment('API_TOKEN');
