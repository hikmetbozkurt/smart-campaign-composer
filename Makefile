TEST_COMPOSE := docker compose -f compose.test.yaml
# -p is stronger than COMPOSE_PROJECT_NAME: "down -v" must never reach the data of the application.
E2E_COMPOSE := docker compose -p smart-campaign-composer-e2e -f compose.yaml -f compose.e2e.yaml
EVAL_COMPOSE := docker compose -p smart-campaign-composer-eval -f compose.yaml -f compose.eval.yaml
 
.PHONY: test
test:
	$(TEST_COMPOSE) build
	$(TEST_COMPOSE) run --rm backend-test
	$(TEST_COMPOSE) run --rm frontend-test
	$(TEST_COMPOSE) down
	$(E2E_COMPOSE) down -v
	$(E2E_COMPOSE) build
	$(E2E_COMPOSE) run --rm e2e
	$(E2E_COMPOSE) down -v
 
# Uses Claude when .env has ANTHROPIC_API_KEY, and that costs money. Otherwise the mock LLM.
.PHONY: eval
eval:
	$(EVAL_COMPOSE) down -v
	$(EVAL_COMPOSE) build setup eval
	$(EVAL_COMPOSE) run --rm eval
	$(EVAL_COMPOSE) down -v
 