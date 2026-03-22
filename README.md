# AgentSpec Deploy

Deploy and packaging tool for IntentLang agents.

## Installation

```bash
go install github.com/agentspecx/deploy/cmd/agentspec-deploy@latest
```

## Usage

```bash
# Plan changes
agentspec-deploy plan agent.ias

# Apply changes
agentspec-deploy apply agent.ias

# Package for deployment
agentspec-deploy package agent.ias --format docker

# Export manifests
agentspec-deploy export agent.ias --adapter kubernetes -o manifests/
```

## Related Repositories

- [agentspecx/agentspec](https://github.com/agentspecx/agentspec) — Core CLI and public packages
- [agentspecx/operator](https://github.com/agentspecx/operator) — Kubernetes operator
- [agentspecx/compiler](https://github.com/agentspecx/compiler) — Framework compilation

## License

See [LICENSE](LICENSE).
