TEST_COMPOSE := docker compose -f compose.test.yaml
 
.PHONY: test
test:
	$(TEST_COMPOSE) build
	$(TEST_COMPOSE) run --rm backend-test
	$(TEST_COMPOSE) run --rm frontend-test
	$(TEST_COMPOSE) down
 