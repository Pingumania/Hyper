/// <reference types="vitest/config" />
import adapter from '@sveltejs/adapter-static';
import { sveltekit } from '@sveltejs/kit/vite';
import tailwindcss from '@tailwindcss/vite';
import { defineConfig } from 'vite';

export default defineConfig({
	plugins: [
		tailwindcss(),
		// The Go server answers every client route with index.html.
		sveltekit({ adapter: adapter({ fallback: 'index.html' }) })
	],
	server: { proxy: { '/api': 'http://localhost:8080', '/feed': 'http://localhost:8080', '/images': 'http://localhost:8080' } },
	test: { include: ['src/**/*.test.ts'] }
});
