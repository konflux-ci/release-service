/*
Copyright 2022.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package v1alpha1

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

var _ = Describe("ReleaseServiceConfig type", func() {
	When("IsPipelineOverridden method is called", func() {
		var releaseServiceConfig *ReleaseServiceConfig

		BeforeEach(func() {
			releaseServiceConfig = &ReleaseServiceConfig{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "config",
					Namespace: "default",
				},
			}
		})

		It("should return false if the resource is not overridden", func() {
			Expect(releaseServiceConfig.IsPipelineOverridden("foo", "bar", "baz")).To(BeFalse())
		})

		It("should return true if the resource is overridden", func() {
			releaseServiceConfig.Spec.EmptyDirOverrides = []EmptyDirOverrides{
				{"foo", "bar", "baz"},
			}
			Expect(releaseServiceConfig.IsPipelineOverridden("foo", "bar", "baz")).To(BeTrue())
		})

		It("should return true if the resource is overridden using a regex expression in the url field", func() {
			releaseServiceConfig.Spec.EmptyDirOverrides = []EmptyDirOverrides{
				{".*", "bar", "baz"},
			}
			Expect(releaseServiceConfig.IsPipelineOverridden("foo", "bar", "baz")).To(BeTrue())
		})

		It("should return true if the resource is overridden using a regex expression in the revision field", func() {
			releaseServiceConfig.Spec.EmptyDirOverrides = []EmptyDirOverrides{
				{"foo", ".*", "baz"},
			}
			Expect(releaseServiceConfig.IsPipelineOverridden("foo", "bar", "baz")).To(BeTrue())
		})

		It("should return false if the resource is overridden using a regex expression in the pathInRepo field", func() {
			releaseServiceConfig.Spec.EmptyDirOverrides = []EmptyDirOverrides{
				{"foo", "bar", ".*"},
			}
			Expect(releaseServiceConfig.IsPipelineOverridden("foo", "bar", "baz")).To(BeFalse())
		})
	})

	When("IsGitResolverAllowed method is called", func() {
		var releaseServiceConfig *ReleaseServiceConfig

		BeforeEach(func() {
			releaseServiceConfig = &ReleaseServiceConfig{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "config",
					Namespace: "default",
				},
			}
		})

		It("should return true if AllowedGitResolvers is empty", func() {
			releaseServiceConfig.Spec.AllowedGitResolvers = []GitResolverRule{}
			Expect(releaseServiceConfig.IsGitResolverAllowed(
				"https://github.com/any/repo",
				"any-branch",
			)).To(BeTrue())
		})

		It("should return true if URL and revision match an allowed entry using exact string match", func() {
			releaseServiceConfig.Spec.AllowedGitResolvers = []GitResolverRule{
				{
					Url:       "https://github.com/konflux-ci/release-service-catalog",
					Revisions: []string{"main", "production"},
				},
			}
			Expect(releaseServiceConfig.IsGitResolverAllowed(
				"https://github.com/konflux-ci/release-service-catalog",
				"main",
			)).To(BeTrue())
		})

		It("should return false if URL has .git suffix but allowed entry does not (exact match)", func() {
			releaseServiceConfig.Spec.AllowedGitResolvers = []GitResolverRule{
				{
					Url:       "https://github.com/konflux-ci/release-service-catalog",
					Revisions: []string{"main"},
				},
			}
			Expect(releaseServiceConfig.IsGitResolverAllowed(
				"https://github.com/konflux-ci/release-service-catalog.git",
				"main",
			)).To(BeFalse())
		})

		It("should return true if using regex pattern that matches both with and without .git", func() {
			releaseServiceConfig.Spec.AllowedGitResolvers = []GitResolverRule{
				{
					Url:       "^https://github\\.com/konflux-ci/release-service-catalog(\\.git)?$",
					Revisions: []string{"main", "production"},
				},
			}
			Expect(releaseServiceConfig.IsGitResolverAllowed(
				"https://github.com/konflux-ci/release-service-catalog",
				"main",
			)).To(BeTrue())

			Expect(releaseServiceConfig.IsGitResolverAllowed(
				"https://github.com/konflux-ci/release-service-catalog.git",
				"main",
			)).To(BeTrue())
		})

		It("should return false if URL matches but revision does not", func() {
			releaseServiceConfig.Spec.AllowedGitResolvers = []GitResolverRule{
				{
					Url:       "https://github.com/konflux-ci/release-service-catalog",
					Revisions: []string{"main", "production"},
				},
			}
			Expect(releaseServiceConfig.IsGitResolverAllowed(
				"https://github.com/konflux-ci/release-service-catalog",
				"develop",
			)).To(BeFalse())
		})

		It("should return false if URL does not match", func() {
			releaseServiceConfig.Spec.AllowedGitResolvers = []GitResolverRule{
				{
					Url:       "https://github.com/konflux-ci/release-service-catalog",
					Revisions: []string{"main"},
				},
			}
			Expect(releaseServiceConfig.IsGitResolverAllowed(
				"https://github.com/unauthorized/repo",
				"main",
			)).To(BeFalse())
		})

		It("should return false if regex pattern does not match unintended URLs", func() {
			releaseServiceConfig.Spec.AllowedGitResolvers = []GitResolverRule{
				{
					Url:       "^https://github\\.com/konflux-ci/foo(\\.git)?$",
					Revisions: []string{"main"},
				},
			}
			// Should not match foo.bar
			Expect(releaseServiceConfig.IsGitResolverAllowed(
				"https://github.com/konflux-ci/foo.bar",
				"main",
			)).To(BeFalse())
		})

		It("should return true for any revision if URL matches and has no revision restrictions", func() {
			releaseServiceConfig.Spec.AllowedGitResolvers = []GitResolverRule{
				{
					Url: "https://gitlab.cee.redhat.com/signing/signing",
					// No revisions specified
				},
			}
			Expect(releaseServiceConfig.IsGitResolverAllowed(
				"https://gitlab.cee.redhat.com/signing/signing",
				"any-branch-name",
			)).To(BeTrue())
		})

		It("should handle multiple allowed repositories with mixed exact and regex patterns", func() {
			releaseServiceConfig.Spec.AllowedGitResolvers = []GitResolverRule{
				{
					Url:       "https://github.com/konflux-ci/release-service-catalog",
					Revisions: []string{"main", "production"},
				},
				{
					Url:       "https://github.com/konflux-ci/release-service-catalog.git",
					Revisions: []string{"main", "production"},
				},
				{
					Url: "^https://gitlab\\.cee\\.redhat\\.com/signing/signing(\\.git)?$",
				},
			}

			Expect(releaseServiceConfig.IsGitResolverAllowed(
				"https://github.com/konflux-ci/release-service-catalog.git",
				"main",
			)).To(BeTrue())

			Expect(releaseServiceConfig.IsGitResolverAllowed(
				"https://gitlab.cee.redhat.com/signing/signing",
				"feature-branch",
			)).To(BeTrue())

			Expect(releaseServiceConfig.IsGitResolverAllowed(
				"https://gitlab.cee.redhat.com/signing/signing.git",
				"feature-branch",
			)).To(BeTrue())

			Expect(releaseServiceConfig.IsGitResolverAllowed(
				"https://github.com/konflux-ci/release-service-catalog",
				"develop",
			)).To(BeFalse())
		})

		It("should support regex patterns for revisions", func() {
			releaseServiceConfig.Spec.AllowedGitResolvers = []GitResolverRule{
				{
					Url: "https://github.com/konflux-ci/release-service-catalog",
					Revisions: []string{
						"^release-.*$",       // All release branches
						"^v[0-9]+\\.[0-9]+$", // Version tags like v1.0, v2.1
						"main",               // Exact match for main
					},
				},
			}

			// Should match release branches
			Expect(releaseServiceConfig.IsGitResolverAllowed(
				"https://github.com/konflux-ci/release-service-catalog",
				"release-1.0",
			)).To(BeTrue())

			Expect(releaseServiceConfig.IsGitResolverAllowed(
				"https://github.com/konflux-ci/release-service-catalog",
				"release-2.5-beta",
			)).To(BeTrue())

			// Should match version tags
			Expect(releaseServiceConfig.IsGitResolverAllowed(
				"https://github.com/konflux-ci/release-service-catalog",
				"v1.0",
			)).To(BeTrue())

			Expect(releaseServiceConfig.IsGitResolverAllowed(
				"https://github.com/konflux-ci/release-service-catalog",
				"v2.5",
			)).To(BeTrue())

			// Should match exact string
			Expect(releaseServiceConfig.IsGitResolverAllowed(
				"https://github.com/konflux-ci/release-service-catalog",
				"main",
			)).To(BeTrue())

			// Should NOT match non-matching patterns
			Expect(releaseServiceConfig.IsGitResolverAllowed(
				"https://github.com/konflux-ci/release-service-catalog",
				"develop",
			)).To(BeFalse())

			Expect(releaseServiceConfig.IsGitResolverAllowed(
				"https://github.com/konflux-ci/release-service-catalog",
				"feature-xyz",
			)).To(BeFalse())

			Expect(releaseServiceConfig.IsGitResolverAllowed(
				"https://github.com/konflux-ci/release-service-catalog",
				"v1.0.1", // Doesn't match the version pattern
			)).To(BeFalse())
		})

		It("should fail ALL requests if ANY revision regex is invalid", func() {
			releaseServiceConfig.Spec.AllowedGitResolvers = []GitResolverRule{
				{
					Url: "https://github.com/konflux-ci/release-service-catalog",
					Revisions: []string{
						"main",
						"^[invalid(regex$", // Invalid regex
						"production",
					},
				},
			}

			// Should fail even for valid exact match revisions
			allowed, err := releaseServiceConfig.IsGitResolverAllowed(
				"https://github.com/konflux-ci/release-service-catalog",
				"main",
			)
			Expect(err).To(HaveOccurred())
			Expect(allowed).To(BeFalse())

			allowed, err = releaseServiceConfig.IsGitResolverAllowed(
				"https://github.com/konflux-ci/release-service-catalog",
				"production",
			)
			Expect(err).To(HaveOccurred())
			Expect(allowed).To(BeFalse())
		})

		It("should fail closed (deny) when encountering invalid regex pattern", func() {
			releaseServiceConfig.Spec.AllowedGitResolvers = []GitResolverRule{
				{
					Url:       "^[invalid(regex$", // Invalid regex - should fail closed
					Revisions: []string{"main"},
				},
			}
			// Should return false (deny) to fail closed on invalid regex
			allowed, err := releaseServiceConfig.IsGitResolverAllowed(
				"https://github.com/konflux-ci/release-service-catalog",
				"main",
			)
			Expect(err).To(HaveOccurred())
			Expect(allowed).To(BeFalse())
		})

		It("should fail ALL requests if ANY entry has invalid regex (prevents partial enforcement)", func() {
			releaseServiceConfig.Spec.AllowedGitResolvers = []GitResolverRule{
				{
					Url:       "https://github.com/konflux-ci/release-service-catalog",
					Revisions: []string{"main"},
				},
				{
					Url:       "^[invalid(regex$", // Invalid regex in second entry
					Revisions: []string{"main"},
				},
				{
					Url:       "https://github.com/konflux-ci/other-repo",
					Revisions: []string{"main"},
				},
			}
			// Should fail even for URLs that would match valid entries
			// This prevents partial enforcement where admin thinks config is working
			// but some entries are silently broken
			allowed, err := releaseServiceConfig.IsGitResolverAllowed(
				"https://github.com/konflux-ci/release-service-catalog",
				"main",
			)
			Expect(err).To(HaveOccurred())
			Expect(allowed).To(BeFalse())

			allowed, err = releaseServiceConfig.IsGitResolverAllowed(
				"https://github.com/konflux-ci/other-repo",
				"main",
			)
			Expect(err).To(HaveOccurred())
			Expect(allowed).To(BeFalse())
		})
	})

	When("ValidateGitResolverPatterns method is called", func() {
		var releaseServiceConfig *ReleaseServiceConfig

		BeforeEach(func() {
			releaseServiceConfig = &ReleaseServiceConfig{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "config",
					Namespace: "default",
				},
			}
		})

		It("should return no error when all patterns are valid", func() {
			releaseServiceConfig.Spec.AllowedGitResolvers = []GitResolverRule{
				{
					Url:       "^https://github\\.com/org/repo(\\.git)?$",
					Revisions: []string{"main", "^release-.*$"},
				},
				{
					Url:       "https://gitlab.com/org/repo",
					Revisions: []string{"production"},
				},
			}

			err := releaseServiceConfig.ValidateGitResolverPatterns()
			Expect(err).NotTo(HaveOccurred())
		})

		It("should return error for invalid URL regex", func() {
			releaseServiceConfig.Spec.AllowedGitResolvers = []GitResolverRule{
				{
					Url:       "^[invalid(regex$",
					Revisions: []string{"main"},
				},
			}

			err := releaseServiceConfig.ValidateGitResolverPatterns()
			Expect(err).To(HaveOccurred())
			Expect(err.Error()).To(ContainSubstring("AllowedGitResolvers[0].Url"))
			Expect(err.Error()).To(ContainSubstring("^[invalid(regex$"))
		})

		It("should return error for invalid revision regex", func() {
			releaseServiceConfig.Spec.AllowedGitResolvers = []GitResolverRule{
				{
					Url:       "https://github.com/org/repo",
					Revisions: []string{"main", "^[invalid(regex$"},
				},
			}

			err := releaseServiceConfig.ValidateGitResolverPatterns()
			Expect(err).To(HaveOccurred())
			Expect(err.Error()).To(ContainSubstring("AllowedGitResolvers[0].Revisions[1]"))
			Expect(err.Error()).To(ContainSubstring("^[invalid(regex$"))
		})

		It("should return multiple errors when multiple patterns are invalid", func() {
			releaseServiceConfig.Spec.AllowedGitResolvers = []GitResolverRule{
				{
					Url:       "^[invalid1$",
					Revisions: []string{"main"},
				},
				{
					Url:       "https://github.com/org/repo",
					Revisions: []string{"^[invalid2$", "production", "^[invalid3$"},
				},
			}

			err := releaseServiceConfig.ValidateGitResolverPatterns()
			Expect(err).To(HaveOccurred())
			Expect(err.Error()).To(ContainSubstring("AllowedGitResolvers[0].Url"))
			Expect(err.Error()).To(ContainSubstring("AllowedGitResolvers[1].Revisions[0]"))
			Expect(err.Error()).To(ContainSubstring("AllowedGitResolvers[1].Revisions[2]"))
		})

		It("should not validate exact string matches as regex", func() {
			releaseServiceConfig.Spec.AllowedGitResolvers = []GitResolverRule{
				{
					Url:       "https://github.com/org/repo[invalid",
					Revisions: []string{"branch[invalid"},
				},
			}

			// Should not error because these aren't treated as regex (no ^ and $)
			err := releaseServiceConfig.ValidateGitResolverPatterns()
			Expect(err).NotTo(HaveOccurred())
		})
	})
})
