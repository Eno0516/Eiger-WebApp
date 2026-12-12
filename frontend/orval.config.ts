import { defineConfig } from 'orval'

export default defineConfig({
  eiger: {
    input: '../document/api/dist/openapi.yaml',
    output: {
      mode: 'split',
      target: './gen/src/eigerWebAppAPI.ts',
      schemas: './gen/src/model',
      client: 'react-query',
      override: {
        mutator: {
          path: './gen/src/mutator.ts',
          name: 'customMutator',
        },
      },
    },
  },
})
