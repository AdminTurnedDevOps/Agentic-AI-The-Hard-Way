IMAGE ?= docker.io/adminturneddevops/testmcp
TAG ?= 0.1.0
PLATFORMS ?= linux/amd64,linux/arm64
PY := .venv/bin/python

.PHONY: setup test lint build run smoke push clean

setup:
	uv venv --python 3.13 .venv
	uv pip install --python $(PY) -r requirements-dev.txt

test:
	$(PY) -m pytest -q

lint:
	$(PY) -m mypy

build:
	docker build -t $(IMAGE):$(TAG) .

run: build
	docker run --rm -p 8080:80 --name testmcp $(IMAGE):$(TAG)

smoke: build
	./smoke-test.sh $(IMAGE):$(TAG)

push: test lint
	docker buildx build --platform $(PLATFORMS) -t $(IMAGE):$(TAG) --push .

clean:
	-docker rmi $(IMAGE):$(TAG)
	rm -rf .venv .pytest_cache .mypy_cache tests/__pycache__ __pycache__
