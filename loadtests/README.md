# Load tests

The load tests run in k6 and target the `access-management` Compose service.

## Run

Start the application with a separate Compose project for load testing:

```sh
ACCESS_MANAGEMENT_PORT=8081 docker compose -p access-management-loadtest --profile testing up -d access-management
```

Then run the tenant test:

```sh
docker compose -p access-management-loadtest --profile testing run --rm k6 run /scripts/tenants.js
```

The script uses `http://access-management:8080/tenants`; the host port configured by
`ACCESS_MANAGEMENT_PORT` only needs to differ from the port used by the main Compose project.

## Compose project and data isolation

Use a project name other than the project used for normal development, for example
`access-management-loadtest`. Compose prefixes volumes with the project name, so this
testing project gets separate volumes (including `access-db`) rather than sharing the
main project's database volume.

For example, the main project may use `access-management` on port 8080, while the load-test
project uses `access-management-loadtest` on port 8081:

```sh
docker compose -p access-management up -d
ACCESS_MANAGEMENT_PORT=8081 docker compose -p access-management-loadtest --profile testing up -d access-management
```

Stop the load-test project and remove its containers (and optionally its isolated volumes):

```sh
docker compose -p access-management-loadtest down
docker compose -p access-management-loadtest down -v
```