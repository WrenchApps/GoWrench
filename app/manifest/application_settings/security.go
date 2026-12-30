package application_settings

import (
	"fmt"
	"wrench/app/manifest/security"
)

type Gateway struct {
	Rules   map[string]*security.Rule
	Schemas map[string]*security.Schema
	Prefix  string
}

func (s *ApplicationSettings) PrepareSecurity() error {
	g, err := s.compileSecurity()
	if err == nil {
		s.gateway = g
	}
	return err
}

func (s *ApplicationSettings) Gateway() (*Gateway, error) {
	if s.gateway != nil {
		return s.gateway, nil
	}
	return s.compileSecurity()
}

func (s *ApplicationSettings) compileSecurity() (*Gateway, error) {
	if err := s.Outbound.Valid(); err != nil {
		return nil, err
	}
	if s.Outbound != nil {
		for _, a := range s.Actions {
			if a != nil && a.Http != nil && a.Http.Request != nil && a.Http.Request.Insecure {
				return nil, fmt.Errorf("outbound incompatible with insecure httpRequest %q", a.Id)
			}
		}
	}
	schemas, err := security.CompileSchemas(s.Schemas)
	if err != nil {
		return nil, err
	}
	redis := map[string]bool{}
	if s.Connections != nil {
		for _, c := range s.Connections.Redis {
			if c != nil {
				redis[c.Id] = true
			}
		}
	}
	rules, err := security.CompilePolicies(s.SecurityPolicies, s.APIKeys, redis)
	if err != nil {
		return nil, err
	}
	g := &Gateway{rules, schemas, "x-gowrench-"}
	if s.Service != nil {
		g.Prefix = s.Service.GetConfigHttpHeadersPrefixPropagation()
	}
	return g, s.validateGatewayRefs(g)
}

func (s *ApplicationSettings) validateGatewayRefs(g *Gateway) error {
	if s.Api == nil {
		return nil
	}
	if id := s.Api.DefaultSecurityPolicyID; id != "" && g.Rules[id] == nil {
		return fmt.Errorf("unknown api.defaultSecurityPolicyId %q", id)
	}
	for _, ep := range s.Api.Endpoints {
		if id := ep.SecurityPolicyID; id != "" && g.Rules[id] == nil {
			return fmt.Errorf("route %s unknown securityPolicyId %q", ep.Route, id)
		}
		if ep.ProjectResponse && ep.ResponseSchemaID == "" {
			return fmt.Errorf("route %s projectResponse requires responseSchemaId", ep.Route)
		}
		if id := ep.ResponseSchemaID; id != "" {
			schema := g.Schemas[id]
			if schema == nil {
				return fmt.Errorf("route %s unknown responseSchemaId %q", ep.Route, id)
			}
			if ep.StreamResponse {
				return fmt.Errorf("route %s responseSchemaId incompatible with streamResponse", ep.Route)
			}
			if ep.ProjectResponse {
				if err := schema.CheckProjection(); err != nil {
					return fmt.Errorf("route %s projectResponse: %w", ep.Route, err)
				}
			}
		}
		if id := ep.SchemaID; id != "" && g.Schemas[id] == nil {
			return fmt.Errorf("route %s unknown schemaId %q", ep.Route, id)
		}

	}
	return nil
}
