# Tenant load test

This k6 test sends requests to the tenant API. It runs 5 virtual users for 30 seconds. Each user repeats the same flow:

1. Create a tenant with a unique name.
2. Fetch it by ID and by name.
3. Update its name and description.
4. List tenants.
5. Delete the tenant it created.

The test checks response statuses, response messages, and tenant fields for the create, fetch, and update requests. The list check verifies that the request succeeds; it does not check the returned list contents. The script does not set performance thresholds, so k6 reports request metrics and check results but does not fail based on response time.

## Run

Start the application and k6 in a separate Compose project. A separate project keeps the load test database and logs isolated from your regular development environment:

```sh
docker compose -p access-management-loadtest --profile testing up -d access-management
docker compose -p access-management-loadtest --profile testing run --rm k6 run /scripts/tenants.js
```

The k6 container sends requests to `http://access-management:8080/tenants` over the Compose network. If your regular application is already using host port 8080, give the load test a different host port:

```sh
ACCESS_MANAGEMENT_PORT=8081 docker compose -p access-management-loadtest --profile testing up -d access-management
```

The host port is only for access from your machine; k6 still connects to port 8080 inside Compose.

## Stop

Stop and remove the load test containers and network:

```sh
docker compose -p access-management-loadtest down
```

To also remove the load test project's database and log volumes:

```sh
docker compose -p access-management-loadtest down -v
```
