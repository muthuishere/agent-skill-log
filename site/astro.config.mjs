// @ts-check
import { defineConfig } from 'astro/config';
import starlight from '@astrojs/starlight';
import starlightLlmsTxt from 'starlight-llms-txt';

// Project GitHub Pages: https://muthuishere.github.io/agent-skill-log
// https://astro.build/config
export default defineConfig({
	site: 'https://muthuishere.github.io',
	base: '/agent-skill-log',
	integrations: [
		starlight({
			title: 'agent-skill-log',
			tableOfContents: false,
			description:
				'Usage analytics for agent skills, stored in your own GitHub repo. Spool locally, batch-ship NDJSON via gh, aggregate server-side, view on a dashboard. No servers, no vendor, consent-first.',
			plugins: [
				starlightLlmsTxt({
					projectName: 'agent-skill-log',
					description:
						'Git-backed usage analytics for agent skills: a Go CLI plus a stdlib-only Python logger that spool events locally, debounce-flush batches to a GitHub repo via gh, aggregate them server-side into summaries, and publish a dashboard from a template repo.',
					details:
						'Builders run `logrepo init` to provision a private data repo and a dashboard repo, then bundle analytics_log.py + logrepo.json inside each skill. Consumers install nothing and are asked for consent once per machine. Events carry ts, user, host, skill, event, tool, os, arch, project and client; seventeen summary files feed the dashboard. Transport is pluggable: the GitHub Contents API by default, or any HTTP ingest endpoint.',
				}),
			],
			customCss: ['@fontsource-variable/inter', './src/styles/deemwar.css'],
			social: [
				{ icon: 'github', label: 'GitHub', href: 'https://github.com/muthuishere/agent-skill-log' },
			],
			sidebar: [
				{
					label: 'Start here',
					items: [
						{ label: 'Quickstart', slug: 'quickstart' },
						{ label: 'Onboard a skill — step by step', slug: 'onboard-a-skill' },
						{ label: 'How it works', slug: 'how-it-works' },
					],
				},
				{
					label: 'Guides',
					items: [
						{ label: 'Builder — instrument your skills', slug: 'guides/builder' },
						{ label: 'Consumer — what is collected', slug: 'guides/consumer' },
						{ label: 'Operations & troubleshooting', slug: 'guides/operations' },
					],
				},
				{
					label: 'Reference',
					items: [
						{ label: 'Metrics & event schema', slug: 'reference/metrics' },
						{ label: 'CLI commands', slug: 'reference/cli' },
						{ label: 'Design records (ADRs)', slug: 'reference/design' },
					],
				},
			],
		}),
	],
});
