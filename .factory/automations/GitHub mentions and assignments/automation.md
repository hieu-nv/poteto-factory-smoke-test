---
enabled: false
triggers:
  - provider: github
    event: issue_mentioned
    filter:
      labels:
        - factory:poteto-factory
      mentioned:
        - warp
        - warp-factory
      repos:
        - hieu-nv/poteto-factory-smoke-test
  - provider: github
    event: pull_request_mentioned
    filter:
      labels:
        - factory:poteto-factory
      mentioned:
        - warp
        - warp-factory
      repos:
        - hieu-nv/poteto-factory-smoke-test
  - provider: github
    event: issue_assigned
    filter:
      assignees:
        - warp
        - warp-factory
      labels:
        - factory:poteto-factory
      repos:
        - hieu-nv/poteto-factory-smoke-test
  - provider: github
    event: pull_request_assigned
    filter:
      assignees:
        - warp
        - warp-factory
      labels:
        - factory:poteto-factory
      repos:
        - hieu-nv/poteto-factory-smoke-test
---

