package github

import (
	"fmt"
	"maps"
	"net/http"
	"net/http/httptest"
	"regexp"
	"testing"

	gh "github.com/google/go-github/v92/github"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	"github.com/hashicorp/terraform-plugin-testing/helper/acctest"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
)

func TestAccGithubRepositoryEnvironment(t *testing.T) {
	t.Parallel()

	t.Run("create", func(t *testing.T) {
		t.Parallel()

		randomID := acctest.RandStringFromCharSet(5, acctest.CharSetAlphaNum)
		repoName := fmt.Sprintf("%s%s", testResourcePrefix, randomID)
		envName := "test"

		config := fmt.Sprintf(`
resource "github_team" "test" {
	name        = "%[1]s"
	description = "test"
	privacy     = "closed"
}

resource "github_repository" "test" {
	name       = "%[1]s"
	visibility = "public"
}

resource "github_team_repository" "test" {
	team_id    = github_team.test.id
	repository = github_repository.test.name
	permission = "pull"
}

resource "github_repository_environment" "test" {
	repository  = github_repository.test.name
	environment = "%s"

	can_admins_bypass   = false
	wait_timer          = 10000
	prevent_self_review = true

	reviewers {
		teams = [github_team_repository.test.team_id]
	}

	deployment_branch_policy {
		protected_branches     = true
		custom_branch_policies = false
	}
}
`, repoName, envName)

		resource.Test(t, resource.TestCase{
			PreCheck:          func() { skipUnlessHasOrgs(t) },
			ProviderFactories: providerFactories,
			Steps: []resource.TestStep{
				{
					Config: config,
					ConfigStateChecks: []statecheck.StateCheck{
						statecheck.ExpectKnownValue("github_repository_environment.test", tfjsonpath.New("repository_id"), knownvalue.NotNull()),
					},
				},
			},
		})
	})

	t.Run("create_with_id_separator_in_name", func(t *testing.T) {
		t.Parallel()

		randomID := acctest.RandStringFromCharSet(5, acctest.CharSetAlphaNum)
		repoName := fmt.Sprintf("%s%s", testResourcePrefix, randomID)

		config := fmt.Sprintf(`
resource "github_repository" "test" {
	name       = "%s"
	visibility = "public"
}

resource "github_repository_environment" "test" {
	repository  = github_repository.test.name
	environment = "environment:test"
}
`, repoName)

		resource.Test(t, resource.TestCase{
			PreCheck:          func() { skipUnlessHasOrgs(t) },
			ProviderFactories: providerFactories,
			Steps: []resource.TestStep{
				{
					Config: config,
					ConfigStateChecks: []statecheck.StateCheck{
						statecheck.ExpectKnownValue("github_repository_environment.test", tfjsonpath.New("repository_id"), knownvalue.NotNull()),
					},
				},
			},
		})
	})

	t.Run("update_to_remove_reviewers", func(t *testing.T) {
		t.Parallel()

		randomID := acctest.RandStringFromCharSet(5, acctest.CharSetAlphaNum)
		repoName := fmt.Sprintf("%s%s", testResourcePrefix, randomID)
		envName := "test"

		preConfig := fmt.Sprintf(`
resource "github_team" "test" {
	name        = "%[1]s"
	description = "test"
	privacy     = "closed"
}

resource "github_repository" "test" {
	name      = "%[1]s"
	visibility = "public"
}

resource "github_team_repository" "test" {
	team_id    = github_team.test.id
	repository = github_repository.test.name
	permission = "pull"
}
`, repoName)

		config := fmt.Sprintf(`
%s

resource "github_repository_environment" "test" {
	repository  = github_repository.test.name
	environment = "%s"

	reviewers {
		teams = [github_team_repository.test.team_id]
	}
}
`, preConfig, envName)

		configUpdated := fmt.Sprintf(`
%s

resource "github_repository_environment" "test" {
	repository  = github_repository.test.name
	environment = "%s"
}
`, preConfig, envName)

		resource.Test(t, resource.TestCase{
			PreCheck:          func() { skipUnlessHasOrgs(t) },
			ProviderFactories: providerFactories,
			Steps: []resource.TestStep{
				{
					Config: config,
					ConfigStateChecks: []statecheck.StateCheck{
						statecheck.ExpectKnownValue("github_repository_environment.test", tfjsonpath.New("repository_id"), knownvalue.NotNull()),
						statecheck.ExpectKnownValue("github_repository_environment.test", tfjsonpath.New("reviewers"), knownvalue.ListSizeExact(1)),
					},
				},
				{
					Config: configUpdated,
					ConfigStateChecks: []statecheck.StateCheck{
						statecheck.ExpectKnownValue("github_repository_environment.test", tfjsonpath.New("reviewers"), knownvalue.ListSizeExact(0)),
					},
				},
			},
		})
	})

	t.Run("update_to_add_reviewers", func(t *testing.T) {
		t.Parallel()

		randomID := acctest.RandStringFromCharSet(5, acctest.CharSetAlphaNum)
		repoName := fmt.Sprintf("%s%s", testResourcePrefix, randomID)
		envName := "test"

		preConfig := fmt.Sprintf(`
resource "github_team" "test" {
	name        = "%[1]s"
	description = "test"
	privacy     = "closed"
}

resource "github_repository" "test" {
	name      = "%[1]s"
	visibility = "public"
}

resource "github_team_repository" "test" {
	team_id    = github_team.test.id
	repository = github_repository.test.name
	permission = "pull"
}
`, repoName)

		config := fmt.Sprintf(`
%s

resource "github_repository_environment" "test" {
	repository  = github_repository.test.name
	environment = "%s"
}
`, preConfig, envName)

		configUpdated := fmt.Sprintf(`
%s

resource "github_repository_environment" "test" {
	repository  = github_repository.test.name
	environment = "%s"

	reviewers {
		teams = [github_team_repository.test.team_id]
	}
}
`, preConfig, envName)

		resource.Test(t, resource.TestCase{
			PreCheck:          func() { skipUnlessHasOrgs(t) },
			ProviderFactories: providerFactories,
			Steps: []resource.TestStep{
				{
					Config: config,
					ConfigStateChecks: []statecheck.StateCheck{
						statecheck.ExpectKnownValue("github_repository_environment.test", tfjsonpath.New("repository_id"), knownvalue.NotNull()),
						statecheck.ExpectKnownValue("github_repository_environment.test", tfjsonpath.New("reviewers"), knownvalue.ListSizeExact(0)),
					},
				},
				{
					Config: configUpdated,
					ConfigStateChecks: []statecheck.StateCheck{
						statecheck.ExpectKnownValue("github_repository_environment.test", tfjsonpath.New("reviewers"), knownvalue.ListSizeExact(1)),
					},
				},
			},
		})
	})

	t.Run("import", func(t *testing.T) {
		t.Parallel()

		randomID := acctest.RandStringFromCharSet(5, acctest.CharSetAlphaNum)
		repoName := fmt.Sprintf("%s%s", testResourcePrefix, randomID)

		config := fmt.Sprintf(`
resource "github_repository" "test" {
	name       = "%s"
	visibility = "public"
}

resource "github_repository_environment" "test" {
	repository 	= github_repository.test.name
	environment	= "test"
}
`, repoName)

		resource.Test(t, resource.TestCase{
			PreCheck:          func() { skipUnauthenticated(t) },
			ProviderFactories: providerFactories,
			Steps: []resource.TestStep{
				{
					Config: config,
					ConfigStateChecks: []statecheck.StateCheck{
						statecheck.ExpectKnownValue("github_repository_environment.test", tfjsonpath.New("repository_id"), knownvalue.NotNull()),
					},
				},
				{
					ResourceName:            "github_repository_environment.test",
					ImportState:             true,
					ImportStateVerify:       true,
					ImportStateVerifyIgnore: []string{"can_admins_bypass", "prevent_self_review", "reviewers", "wait_timer", "deployment_branch_policy"},
				},
			},
		})
	})

	t.Run("errors_with_more_than_six_reviewers", func(t *testing.T) {
		t.Parallel()

		if len(testAccConf.testOrgUser1) == 0 {
			t.Skip("skipping test that requires GH_TEST_ORG_USER1 env var to be set")
		}

		randomID := acctest.RandStringFromCharSet(5, acctest.CharSetAlphaNum)
		repoName := fmt.Sprintf("%s%s", testResourcePrefix, randomID)

		config := fmt.Sprintf(`
locals {
	team_count = 6
}

data "github_user" "org" {
	username = "%s"
}

resource "github_team" "test" {
	count = local.team_count

	name        = "%[1]s-${count.index}"
	description = "test"
	privacy     = "closed"
}

resource "github_repository" "test" {
	name      = "%[1]s"
	visibility = "public"
}

resource "github_team_repository" "test" {
	count = local.team_count

	team_id    = github_team.test[count.index].id
	repository = github_repository.test.name
	permission = "pull"
}

resource "github_repository_collaborator" "test_repo_collaborator" {
	repository = github_repository.test.name
	username   = data.github_user.org.login
	permission = "push"
}

resource "github_repository_environment" "test" {
	repository  = github_repository.test.name
	environment = "test"

	reviewers {
		teams = github_team_repository.test[*].team_id
		users = [data.github_user.org.id]
	}
}
`, testAccConf.testOrgUser1, repoName)

		resource.Test(t, resource.TestCase{
			PreCheck:          func() { skipUnlessHasOrgs(t) },
			ProviderFactories: providerFactories,
			Steps: []resource.TestStep{
				{
					Config:      config,
					ExpectError: regexp.MustCompile(`reviewers can have at most 6 reviewers`),
				},
			},
		})
	})
}

func TestRepositoryEnvironmentEnterpriseTeamReviewer(t *testing.T) {
	t.Parallel()

	const repoPath = "/repos/example/terraform-provider-test"
	const environmentPath = repoPath + "/environments/release%2Fstable"
	const environment = `{
	  "id": 51,
	  "can_admins_bypass": false,
	  "deployment_branch_policy": {"protected_branches": false, "custom_branch_policies": true},
	  "protection_rules": [{
	    "type": "required_reviewers",
	    "prevent_self_review": true,
	    "reviewers": [
	      {"type": "BusinessTeam", "reviewer": {"id": 13}},
	      {"type": "Team", "reviewer": {"id": 24}},
	      {"type": "User", "reviewer": {"id": 35}}
	    ]
	  }]
	}`

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.EscapedPath() == environmentPath && (r.Method == http.MethodGet || r.Method == http.MethodPut):
			_, _ = fmt.Fprint(w, environment)
		case r.URL.Path == repoPath+"/environments/invalid" && r.Method == http.MethodPut:
			_, _ = fmt.Fprint(w, "<html>invalid response</html>")
		case r.URL.Path == repoPath+"/environments/missing" && r.Method == http.MethodPut:
			_, _ = fmt.Fprint(w, "{}")
		case r.URL.Path == repoPath && r.Method == http.MethodGet:
			_, _ = fmt.Fprint(w, `{"id": 42}`)
		default:
			t.Errorf("unexpected request %s %s", r.Method, r.URL.EscapedPath())
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	api := mustCreateTestGitHubClient(t, server.URL+"/", gh.WithHTTPClient(server.Client()))
	owner := &Owner{name: "example", v3client: api}
	resource := resourceGithubRepositoryEnvironment()
	data := schema.TestResourceDataRaw(t, resource.Schema, map[string]any{
		"repository":          "terraform-provider-test",
		"environment":         "release/stable",
		"prevent_self_review": true,
		"can_admins_bypass":   false,
		"reviewers":           []any{map[string]any{"teams": []any{13}}},
	})

	if ds := resource.CreateContext(t.Context(), data, owner); ds.HasError() || data.Id() == "" {
		t.Fatalf("create: ID %q, diagnostics %v", data.Id(), ds)
	}
	if ds := resource.UpdateContext(t.Context(), data, owner); ds.HasError() {
		t.Fatalf("update: %v", ds)
	}

	imported := schema.TestResourceDataRaw(t, resource.Schema, nil)
	imported.SetId(data.Id())
	if _, err := resource.Importer.StateContext(t.Context(), imported, owner); err != nil {
		t.Fatal(err)
	}
	if ds := resource.ReadContext(t.Context(), imported, owner); ds.HasError() {
		t.Fatalf("refresh imported environment: %v", ds)
	}
	reviewers := imported.Get("reviewers").([]any)[0].(map[string]any)
	assertIDs := func(key string, want map[int]bool) {
		t.Helper()
		got := make(map[int]bool)
		for _, id := range reviewers[key].(*schema.Set).List() {
			got[id.(int)] = true
		}
		if !maps.Equal(got, want) {
			t.Fatalf("reviewer %s: got %v, want %v", key, got, want)
		}
	}
	assertIDs("teams", map[int]bool{13: true, 24: true})
	assertIDs("users", map[int]bool{35: true})
	if imported.Get("can_admins_bypass") != false || imported.Get("prevent_self_review") != true ||
		imported.Get("deployment_branch_policy.0.custom_branch_policies") != true {
		t.Fatal("import lost environment protections")
	}

	for _, name := range []string{"invalid", "missing"} {
		data := schema.TestResourceDataRaw(t, resource.Schema, map[string]any{
			"repository":  "terraform-provider-test",
			"environment": name,
			"reviewers":   []any{map[string]any{"teams": []any{13}}},
		})
		if ds := resource.CreateContext(t.Context(), data, owner); !ds.HasError() || data.Id() != "" {
			t.Fatalf("%s create response: ID %q, diagnostics %v", name, data.Id(), ds)
		}
	}
}
