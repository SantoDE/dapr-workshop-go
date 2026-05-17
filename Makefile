SERVICES := \
	start-here/pizza-order \
	start-here/pizza-storefront \
	start-here/pizza-kitchen \
	start-here/pizza-delivery \
	start-here/pizza-workflow \
	workflow-workshop/pizza-order \
	workflow-workshop/pizza-storefront \
	workflow-workshop/pizza-kitchen \
	workflow-workshop/pizza-delivery \
	workflow-workshop/pizza-workflow

.PHONY: tidy download build

tidy:
	@for svc in $(SERVICES); do \
		echo "→ $$svc"; \
		cd $$svc && go mod tidy && cd -; \
	done

download:
	@for svc in $(SERVICES); do \
		echo "→ $$svc"; \
		cd $$svc && go mod download && cd -; \
	done

build:
	@for svc in $(SERVICES); do \
		echo "→ $$svc"; \
		cd $$svc && go build ./... && cd -; \
	done
