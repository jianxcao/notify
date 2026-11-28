import { defineConfig } from 'unocss'
import transformerDirectives from '@unocss/transformer-directives'
import presetWind4 from '@unocss/preset-wind4'

export default defineConfig({
  presets: [presetWind4()],
  transformers: [transformerDirectives()],
  theme: {
    colors: {
      canvas: 'var(--bg-canvas)',
      surface: 'var(--bg-surface)',
      elevated: 'var(--bg-elevated)',
      subtle: 'var(--bg-subtle)',
      accent: 'var(--accent-primary)',
      success: 'var(--color-success)',
      warning: 'var(--color-warning)',
      danger: 'var(--color-danger)',
      info: 'var(--color-info)',
    },
  },
  shortcuts: {
    'focus-ring':
      'focus-visible:outline-2 focus-visible:outline-[var(--border-focus)] focus-visible:outline-offset-2',
    'tap-target': 'min-h-[44px] min-w-[44px]',
  },
})
