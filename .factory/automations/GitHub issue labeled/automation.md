---
enabled: false
triggers:
  - provider: github
    event: issue_labeled
    filter:
      labels:
        - factory:poteto-factory
      repos:
        - hieu-nv/poteto-factory-smoke-test
  - provider: github
    event: issue_created
    filter:
      labels:
        - factory:poteto-factory
      repos:
        - hieu-nv/poteto-factory-smoke-test
---

