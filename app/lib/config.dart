/// The API's address. `make run` and `make apk` pass the project's dev-https address with
/// --dart-define, and a release build passes the production one.
const apiBaseUrl = String.fromEnvironment(
  'API_BASE_URL',
  defaultValue: 'https://runner.tail9f6fa3.ts.net:8114',
);
