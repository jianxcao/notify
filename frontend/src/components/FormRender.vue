<script setup lang="ts">
import { defineComponent, h, ref, type PropType, type VNode } from 'vue'
import { get, isString, set } from 'lodash-es'
import type { UIConfig } from '@/store/plugins'
import {
  UiBadge,
  UiIcon,
  UiInput,
  UiSelect,
  UiSwitch,
  UiTextarea,
} from '@/components/ui'

const props = defineProps<{
  config: UIConfig
  model: Record<string, any>
}>()

const EXPRESSION_CACHE = new Map<string, (model: Record<string, any>) => any>()
const EVENT_CACHE = new Map<string, (model: Record<string, any>, event: any) => any>()

const hasOwn = (obj: Record<string, any>, key: string): boolean => {
  return Object.prototype.hasOwnProperty.call(obj, key)
}

const getByPath = (obj: Record<string, any>, path: string): any => {
  if (!isString(path) || !obj) {
    return undefined
  }
  if (hasOwn(obj, path)) {
    return obj[path]
  }
  return get(obj, path)
}

const setByPath = (obj: Record<string, any>, path: string, value: any): void => {
  if (!isString(path) || !obj) {
    return
  }
  if (hasOwn(obj, path)) {
    obj[path] = value
  } else {
    set(obj, path, value)
  }
}

const isExpression = (value: string): boolean => {
  return value.startsWith('{{') && value.endsWith('}}')
}

const extractExpression = (value: string): string => {
  return value.slice(2, -2).trim()
}

const compileExpression = (expression: string): ((model: Record<string, any>) => any) => {
  const cached = EXPRESSION_CACHE.get(expression)
  if (cached) {
    return cached
  }
  const fn = new Function('model', `with(model || {}) { return (${expression}) }`) as (
    m: Record<string, any>
  ) => any
  EXPRESSION_CACHE.set(expression, fn)
  return fn
}

const evalExpressionSafely = (
  expression: string,
  model: Record<string, any>,
  fallback?: any
): any => {
  try {
    return compileExpression(expression)(model)
  } catch (err) {
    console.error('动态表单表达式执行失败:', expression, err)
    return fallback
  }
}

const compileEventHandler = (
  code: string
): ((model: Record<string, any>, event: any) => any) => {
  const cached = EVENT_CACHE.get(code)
  if (cached) {
    return cached
  }
  const handler = new Function(
    'model',
    'event',
    `
      try {
        with(model || {}) {
          return (${code})(event)
        }
      } catch (err) {
        console.error('动态表单事件处理错误:', err)
      }
    `
  ) as (m: Record<string, any>, e: any) => any
  EVENT_CACHE.set(code, handler)
  return handler
}

const normalizeIconName = (raw?: string): string | undefined => {
  if (!raw || !isString(raw)) {
    return undefined
  }
  const trimmed = raw.trim()
  if (!trimmed) {
    return undefined
  }
  const iconMap: Record<string, string> = {
    'mdi-web': 'globe',
    'mdi-earth': 'globe',
    'mdi-key': 'key',
    'mdi-key-variant': 'key',
    'mdi-lock': 'lock',
    'mdi-lock-outline': 'lock',
    'mdi-link': 'link',
    'mdi-link-variant': 'link',
    'mdi-image': 'image',
    'mdi-image-outline': 'image',
    'mdi-magnify': 'search',
    'mdi-code-tags': 'code',
    'mdi-code-json': 'code',
    'mdi-information': 'info',
    'mdi-information-outline': 'info',
    'mdi-alert': 'warning',
    'mdi-alert-outline': 'warning',
    'mdi-alert-circle': 'error',
    'mdi-close-circle': 'error',
    'mdi-check': 'check',
    'mdi-check-circle': 'success',
    'mdi-tune': 'sliders',
    'mdi-cog': 'sliders',
    'mdi-send': 'send',
    'mdi-refresh': 'refresh',
    'mdi-help-circle-outline': 'help',
  }
  return iconMap[trimmed] || trimmed
}

const clampGridSpan = (val: any, fallback: number): number => {
  const parsed = Number(val)
  if (!Number.isFinite(parsed) || parsed < 1) {
    return fallback
  }
  return Math.min(12, Math.max(1, Math.round(parsed)))
}

const sanitizeHtml = (rawHtml: string): string => {
  if (!rawHtml || typeof DOMParser === 'undefined') {
    return ''
  }
  const doc = new DOMParser().parseFromString(rawHtml, 'text/html')
  const blockedTags = ['script', 'iframe', 'object', 'embed', 'link', 'meta', 'style', 'base']
  for (const tag of blockedTags) {
    const nodes = doc.body.querySelectorAll(tag)
    nodes.forEach((node) => node.remove())
  }
  const allElements = doc.body.querySelectorAll('*')
  allElements.forEach((el) => {
    const attrs = Array.from(el.attributes)
    for (const attr of attrs) {
      const attrName = attr.name.toLowerCase()
      const attrVal = attr.value.trim().toLowerCase()
      if (attrName.startsWith('on')) {
        el.removeAttribute(attr.name)
      } else if (
        (attrName === 'href' || attrName === 'src' || attrName === 'xlink:href') &&
        (attrVal.startsWith('javascript:') || attrVal.startsWith('data:text/html'))
      ) {
        el.removeAttribute(attr.name)
      }
    }
  })
  return doc.body.innerHTML
}

const resolveDynamicValue = (rawVal: any, model: Record<string, any>): any => {
  if (isString(rawVal) && isExpression(rawVal)) {
    return evalExpressionSafely(extractExpression(rawVal), model, '')
  }
  return rawVal
}

const mapLegacyClasses = (rawClass: any): string => {
  if (!rawClass) {
    return ''
  }
  const classStr = Array.isArray(rawClass) ? rawClass.join(' ') : String(rawClass)
  const tokens = classStr.split(/\s+/).filter(Boolean)
  const mapped: string[] = []

  for (const token of tokens) {
    if (token === 'text-subtitle-1' || token === 'text-subtitle-2' || token === 'text-h6') {
      mapped.push('fr-section-heading')
    } else if (token === 'text-caption' || token === 'text-body-2') {
      mapped.push('fr-text-muted')
    } else if (token === 'mb-2' || token === 'mb-3' || token === 'mb-4') {
      mapped.push('fr-mb-sm')
    } else {
      mapped.push(token)
    }
  }
  return mapped.join(' ')
}

const FrTagCombobox = defineComponent({
  name: 'FrTagCombobox',
  props: {
    modelValue: {
      type: Array as PropType<string[]>,
      default: () => [],
    },
    label: {
      type: String,
      default: '',
    },
    placeholder: {
      type: String,
      default: '输入标签后按回车或英文逗号添加',
    },
    hint: {
      type: String,
      default: '',
    },
    disabled: {
      type: Boolean,
      default: false,
    },
  },
  emits: ['update:modelValue'],
  setup(comboProps, { emit }) {
    const draft = ref('')

    const commitDraft = () => {
      const raw = draft.value.trim()
      if (!raw) {
        return
      }
      const parts = raw
        .split(',')
        .map((s) => s.trim())
        .filter(Boolean)
      if (parts.length === 0) {
        draft.value = ''
        return
      }
      const next = [...comboProps.modelValue]
      for (const part of parts) {
        if (!next.includes(part)) {
          next.push(part)
        }
      }
      emit('update:modelValue', next)
      draft.value = ''
    }

    const removeTag = (index: number) => {
      if (comboProps.disabled) {
        return
      }
      const next = comboProps.modelValue.filter((_, idx) => idx !== index)
      emit('update:modelValue', next)
    }

    const onKeydown = (e: KeyboardEvent) => {
      if (e.key === 'Enter' || e.key === ',') {
        e.preventDefault()
        commitDraft()
      } else if (e.key === 'Backspace' && !draft.value && comboProps.modelValue.length > 0) {
        removeTag(comboProps.modelValue.length - 1)
      }
    }

    return () =>
      h('div', { class: 'fr-combobox-field' }, [
        comboProps.label
          ? h('label', { class: 'fr-field-label' }, comboProps.label)
          : null,
        h(
          'div',
          {
            class: ['fr-combobox-box', comboProps.disabled ? 'is-disabled' : '']
              .filter(Boolean)
              .join(' '),
          },
          [
            ...comboProps.modelValue.map((tag, idx) =>
              h('span', { key: `${tag}-${idx}`, class: 'fr-tag-chip' }, [
                h('span', { class: 'fr-tag-text' }, tag),
                !comboProps.disabled
                  ? h(
                      'button',
                      {
                        type: 'button',
                        class: 'fr-tag-remove',
                        'aria-label': `移除 ${tag}`,
                        onClick: () => removeTag(idx),
                      },
                      '×'
                    )
                  : null,
              ])
            ),
            h('input', {
              type: 'text',
              class: 'fr-combobox-input',
              value: draft.value,
              disabled: comboProps.disabled,
              placeholder:
                comboProps.modelValue.length === 0 ? comboProps.placeholder : '继续添加...',
              onInput: (e: Event) => {
                draft.value = (e.target as HTMLInputElement).value
              },
              onKeydown,
              onBlur: commitDraft,
            }),
          ]
        ),
        comboProps.hint ? h('p', { class: 'fr-field-hint' }, comboProps.hint) : null,
      ])
  },
})

const parseCommonMeta = (rawProps: Record<string, any> = {}, model: Record<string, any>) => {
  let isVisible = true
  let modelPath: string | null = null
  let currentValue: any = undefined
  const extraEvents: Record<string, any> = {}
  const evaluated: Record<string, any> = {}

  for (const [key, value] of Object.entries(rawProps)) {
    if (key === 'model' || key === 'v-model' || key === 'modelvalue' || key === 'modelValue') {
      if (isString(value)) {
        modelPath = value
        currentValue = getByPath(model, value)
      } else {
        currentValue = value
      }
    } else if (key === 'show' || key === 'v-show') {
      if (isString(value) && isExpression(value)) {
        isVisible = Boolean(evalExpressionSafely(extractExpression(value), model, true))
      } else if (isString(value)) {
        const val = getByPath(model, value)
        isVisible = val !== undefined ? Boolean(val) : true
      } else {
        isVisible = Boolean(value)
      }
    } else if (key.startsWith('on') && key.length > 2) {
      if (isString(value)) {
        const handler = compileEventHandler(value)
        extraEvents[key] = (...args: any[]) => handler(model, args[0])
      } else if (typeof value === 'function') {
        extraEvents[key] = value
      }
    } else {
      evaluated[key] = resolveDynamicValue(value, model)
    }
  }

  const updateModel = (nextVal: any) => {
    if (modelPath) {
      setByPath(model, modelPath, nextVal)
    }
  }

  return {
    isVisible,
    modelPath,
    currentValue,
    updateModel,
    extraEvents,
    evaluated,
  }
}

const normalizeSelectItems = (
  rawItems: any,
  itemTitleKey?: string,
  itemValueKey?: string
): Array<{ title: string; value: any; subtitle?: string; disabled?: boolean } | string> => {
  if (!Array.isArray(rawItems)) {
    return []
  }
  return rawItems.map((item) => {
    if (item === null || item === undefined) {
      return ''
    }
    if (typeof item !== 'object') {
      return String(item)
    }
    const titleKey = itemTitleKey || 'title'
    const valueKey = itemValueKey || 'value'
    const resolvedTitle =
      item[titleKey] ?? item.label ?? item.text ?? item.name ?? String(item[valueKey] ?? '')
    const resolvedValue = item[valueKey] ?? item.id ?? resolvedTitle
    return {
      title: String(resolvedTitle),
      value: resolvedValue,
      subtitle: item.subtitle ? String(item.subtitle) : undefined,
      disabled: Boolean(item.disabled),
    }
  })
}

const mapBadgeVariant = (
  rawColor?: string
): 'primary' | 'success' | 'warning' | 'danger' | 'info' | 'neutral' => {
  switch ((rawColor || '').toLowerCase()) {
    case 'primary':
    case 'accent':
      return 'primary'
    case 'success':
    case 'green':
      return 'success'
    case 'warning':
    case 'orange':
    case 'amber':
      return 'warning'
    case 'error':
    case 'danger':
    case 'red':
      return 'danger'
    case 'info':
    case 'cyan':
    case 'blue':
      return 'info'
    default:
      return 'neutral'
  }
}

const renderChildren = (content: any, model: Record<string, any>): VNode[] => {
  if (!content) {
    return []
  }
  if (Array.isArray(content)) {
    const nodes: VNode[] = []
    for (const child of content) {
      const rendered = renderNode(child, model)
      if (rendered) {
        nodes.push(rendered)
      }
    }
    return nodes
  }
  if (typeof content === 'object') {
    const single = renderNode(content, model)
    return single ? [single] : []
  }
  return []
}

const resolveTextNode = (rawText: any, model: Record<string, any>): string => {
  if (rawText === undefined || rawText === null) {
    return ''
  }
  if (isString(rawText)) {
    if (isExpression(rawText)) {
      const evaluated = evalExpressionSafely(extractExpression(rawText), model, '')
      return evaluated === undefined || evaluated === null ? '' : String(evaluated)
    }
    return rawText
  }
  return String(rawText)
}

const renderNode = (nodeConfig: any, model: Record<string, any>): VNode | null => {
  if (!nodeConfig || typeof nodeConfig !== 'object') {
    return null
  }

  const rawTag = String(nodeConfig.component || 'div').trim()
  const normalizedTag = rawTag.toLowerCase()
  const rawProps = nodeConfig.props && typeof nodeConfig.props === 'object' ? nodeConfig.props : {}
  const meta = parseCommonMeta(rawProps, model)

  const visibilityStyle: Record<string, string> = meta.isVisible ? {} : { display: 'none' }
  const mappedClass = mapLegacyClasses(meta.evaluated.class)
  const inlineStyle =
    meta.evaluated.style && typeof meta.evaluated.style === 'object'
      ? { ...meta.evaluated.style, ...visibilityStyle }
      : visibilityStyle

  // 1. Layout containers: v-card, v-card-text, v-card-title, v-card-subtitle, v-card-actions
  if (normalizedTag === 'v-card' || normalizedTag === 'vcard') {
    return h(
      'div',
      {
        class: ['fr-card', mappedClass].filter(Boolean).join(' '),
        style: inlineStyle,
      },
      renderChildren(nodeConfig.content, model)
    )
  }

  if (normalizedTag === 'v-card-text' || normalizedTag === 'vcardtext') {
    return h(
      'div',
      {
        class: ['fr-card-body', mappedClass].filter(Boolean).join(' '),
        style: inlineStyle,
      },
      renderChildren(nodeConfig.content, model)
    )
  }

  if (normalizedTag === 'v-card-title' || normalizedTag === 'vcardtitle') {
    const textContent = resolveTextNode(nodeConfig.text, model)
    return h(
      'div',
      {
        class: ['fr-card-title', mappedClass].filter(Boolean).join(' '),
        style: inlineStyle,
      },
      textContent ? textContent : renderChildren(nodeConfig.content, model)
    )
  }

  if (normalizedTag === 'v-card-subtitle' || normalizedTag === 'vcardsubtitle') {
    const textContent = resolveTextNode(nodeConfig.text, model)
    return h(
      'div',
      {
        class: ['fr-card-subtitle', mappedClass].filter(Boolean).join(' '),
        style: inlineStyle,
      },
      textContent ? textContent : renderChildren(nodeConfig.content, model)
    )
  }

  if (normalizedTag === 'v-card-actions' || normalizedTag === 'vcardactions') {
    return h(
      'div',
      {
        class: ['fr-card-actions', mappedClass].filter(Boolean).join(' '),
        style: inlineStyle,
      },
      renderChildren(nodeConfig.content, model)
    )
  }

  // 2. Responsive 12-column grid: v-row & v-col
  if (normalizedTag === 'v-row' || normalizedTag === 'vrow') {
    return h(
      'div',
      {
        class: ['fr-row', mappedClass].filter(Boolean).join(' '),
        style: inlineStyle,
      },
      renderChildren(nodeConfig.content, model)
    )
  }

  if (normalizedTag === 'v-col' || normalizedTag === 'vcol') {
    const cols = clampGridSpan(meta.evaluated.cols, 12)
    const rawMd = meta.evaluated.md !== undefined ? clampGridSpan(meta.evaluated.md, cols) : cols
    const defaultSm = rawMd <= 6 && cols === 12 ? 6 : cols
    const sm = meta.evaluated.sm !== undefined ? clampGridSpan(meta.evaluated.sm, defaultSm) : defaultSm
    const md = rawMd
    const lg = meta.evaluated.lg !== undefined ? clampGridSpan(meta.evaluated.lg, md) : md

    return h(
      'div',
      {
        class: ['fr-col', mappedClass].filter(Boolean).join(' '),
        style: {
          ...inlineStyle,
          '--fr-cols': String(cols),
          '--fr-sm': String(sm),
          '--fr-md': String(md),
          '--fr-lg': String(lg),
        },
      },
      renderChildren(nodeConfig.content, model)
    )
  }

  // 3. Divider: v-divider
  if (normalizedTag === 'v-divider' || normalizedTag === 'vdivider') {
    return h('hr', {
      class: ['fr-divider', mappedClass].filter(Boolean).join(' '),
      style: inlineStyle,
    })
  }

  // 4. Text Input: v-text-field
  if (normalizedTag === 'v-text-field' || normalizedTag === 'vtextfield') {
    const rawIcon =
      meta.evaluated['prepend-inner-icon'] ||
      meta.evaluated.prependInnerIcon ||
      meta.evaluated['prepend-icon'] ||
      meta.evaluated.icon
    const isNumberInput = meta.evaluated.type === 'number'
    return h(
      'div',
      { class: ['fr-control-wrap', mappedClass].filter(Boolean).join(' '), style: inlineStyle },
      [
        h(UiInput, {
          modelValue: meta.currentValue ?? '',
          'onUpdate:modelValue': (val: string | number | null) => {
            if (isNumberInput && val !== '' && val !== null) {
              const parsed = Number(val)
              meta.updateModel(Number.isNaN(parsed) ? val : parsed)
            } else {
              meta.updateModel(val ?? '')
            }
          },
          label: meta.evaluated.label ? String(meta.evaluated.label) : undefined,
          placeholder: meta.evaluated.placeholder ? String(meta.evaluated.placeholder) : undefined,
          hint: meta.evaluated.hint ? String(meta.evaluated.hint) : undefined,
          error: meta.evaluated.error ? String(meta.evaluated.error) : undefined,
          type: meta.evaluated.type ? String(meta.evaluated.type) : 'text',
          icon: normalizeIconName(rawIcon),
          clearable: Boolean(meta.evaluated.clearable),
          disabled: Boolean(meta.evaluated.disabled),
          readonly: Boolean(meta.evaluated.readonly),
          required: Boolean(meta.evaluated.required),
          monospace: Boolean(meta.evaluated.monospace),
          ...meta.extraEvents,
        }),
      ]
    )
  }

  // 5. Textarea: v-textarea
  if (normalizedTag === 'v-textarea' || normalizedTag === 'vtextarea') {
    return h(
      'div',
      { class: ['fr-control-wrap', mappedClass].filter(Boolean).join(' '), style: inlineStyle },
      [
        h(UiTextarea, {
          modelValue: meta.currentValue == null ? '' : String(meta.currentValue),
          'onUpdate:modelValue': (val: string | null) => {
            meta.updateModel(val ?? '')
          },
          label: meta.evaluated.label ? String(meta.evaluated.label) : undefined,
          placeholder: meta.evaluated.placeholder ? String(meta.evaluated.placeholder) : undefined,
          hint: meta.evaluated.hint ? String(meta.evaluated.hint) : undefined,
          error: meta.evaluated.error ? String(meta.evaluated.error) : undefined,
          rows: meta.evaluated.rows ? Number(meta.evaluated.rows) : 3,
          disabled: Boolean(meta.evaluated.disabled),
          readonly: Boolean(meta.evaluated.readonly),
          required: Boolean(meta.evaluated.required),
          monospace: Boolean(meta.evaluated.monospace),
          ...meta.extraEvents,
        }),
      ]
    )
  }

  // 6. Select: v-select
  if (normalizedTag === 'v-select' || normalizedTag === 'vselect') {
    const items = normalizeSelectItems(
      meta.evaluated.items,
      meta.evaluated['item-title'] || meta.evaluated.itemTitle,
      meta.evaluated['item-value'] || meta.evaluated.itemValue
    )
    return h(
      'div',
      { class: ['fr-control-wrap', mappedClass].filter(Boolean).join(' '), style: inlineStyle },
      [
        h(UiSelect, {
          modelValue: meta.currentValue,
          'onUpdate:modelValue': (val: any) => {
            meta.updateModel(val)
          },
          items,
          label: meta.evaluated.label ? String(meta.evaluated.label) : undefined,
          placeholder: meta.evaluated.placeholder ? String(meta.evaluated.placeholder) : undefined,
          hint: meta.evaluated.hint ? String(meta.evaluated.hint) : undefined,
          error: meta.evaluated.error ? String(meta.evaluated.error) : undefined,
          multiple: Boolean(meta.evaluated.multiple),
          clearable: Boolean(meta.evaluated.clearable),
          disabled: Boolean(meta.evaluated.disabled),
          required: Boolean(meta.evaluated.required),
          ...meta.extraEvents,
        }),
      ]
    )
  }

  // 7. Combobox: v-combobox (supports string[] tag list or plain string)
  if (normalizedTag === 'v-combobox' || normalizedTag === 'vcombobox') {
    const isArrayMode = Array.isArray(meta.currentValue) || Boolean(meta.evaluated.multiple)
    if (isArrayMode) {
      const normalizedList = Array.isArray(meta.currentValue)
        ? meta.currentValue.map((v: any) => String(v))
        : isString(meta.currentValue) && meta.currentValue.trim()
          ? meta.currentValue
              .split(',')
              .map((s: string) => s.trim())
              .filter(Boolean)
          : []
      return h(
        'div',
        { class: ['fr-control-wrap', mappedClass].filter(Boolean).join(' '), style: inlineStyle },
        [
          h(FrTagCombobox, {
            modelValue: normalizedList,
            'onUpdate:modelValue': (nextList: string[]) => {
              meta.updateModel(nextList)
            },
            label: meta.evaluated.label ? String(meta.evaluated.label) : '',
            placeholder: meta.evaluated.placeholder
              ? String(meta.evaluated.placeholder)
              : '输入后按回车或逗号添加',
            hint: meta.evaluated.hint ? String(meta.evaluated.hint) : '',
            disabled: Boolean(meta.evaluated.disabled),
          }),
        ]
      )
    }

    return h(
      'div',
      { class: ['fr-control-wrap', mappedClass].filter(Boolean).join(' '), style: inlineStyle },
      [
        h(UiInput, {
          modelValue: meta.currentValue ?? '',
          'onUpdate:modelValue': (val: string | number | null) => {
            meta.updateModel(val ?? '')
          },
          label: meta.evaluated.label ? String(meta.evaluated.label) : undefined,
          placeholder: meta.evaluated.placeholder ? String(meta.evaluated.placeholder) : undefined,
          hint: meta.evaluated.hint ? String(meta.evaluated.hint) : undefined,
          clearable: Boolean(meta.evaluated.clearable),
          disabled: Boolean(meta.evaluated.disabled),
        }),
      ]
    )
  }

  // 8. Switch / Checkbox: v-switch, v-checkbox
  if (
    normalizedTag === 'v-switch' ||
    normalizedTag === 'vswitch' ||
    normalizedTag === 'v-checkbox' ||
    normalizedTag === 'vcheckbox'
  ) {
    return h(
      'div',
      { class: ['fr-switch-tile', mappedClass].filter(Boolean).join(' '), style: inlineStyle },
      [
        h(UiSwitch, {
          modelValue: Boolean(meta.currentValue),
          'onUpdate:modelValue': (val: boolean) => {
            meta.updateModel(Boolean(val))
          },
          label: meta.evaluated.label ? String(meta.evaluated.label) : undefined,
          description: meta.evaluated.hint
            ? String(meta.evaluated.hint)
            : meta.evaluated.description
              ? String(meta.evaluated.description)
              : undefined,
          disabled: Boolean(meta.evaluated.disabled),
          size: 'md',
        }),
      ]
    )
  }

  // 9. Alert Banner: v-alert
  if (normalizedTag === 'v-alert' || normalizedTag === 'valert') {
    const alertType = String(meta.evaluated.type || 'info').toLowerCase()
    const iconName =
      alertType === 'error'
        ? 'error'
        : alertType === 'warning'
          ? 'warning'
          : alertType === 'success'
            ? 'success'
            : 'info'
    const alertText =
      resolveTextNode(nodeConfig.text, model) ||
      (meta.evaluated.text ? String(meta.evaluated.text) : '')
    const alertTitle = meta.evaluated.title ? String(meta.evaluated.title) : ''

    return h(
      'div',
      {
        class: ['fr-alert', `fr-alert--${iconName}`, mappedClass].filter(Boolean).join(' '),
        style: inlineStyle,
        role: 'status',
      },
      [
        h(UiIcon, { name: iconName, size: 18, class: 'fr-alert-icon' }),
        h('div', { class: 'fr-alert-content' }, [
          alertTitle ? h('div', { class: 'fr-alert-title' }, alertTitle) : null,
          alertText
            ? h('div', { class: 'fr-alert-text' }, alertText)
            : renderChildren(nodeConfig.content, model),
        ]),
      ]
    )
  }

  // 10. Chip / Badge: v-chip
  if (normalizedTag === 'v-chip' || normalizedTag === 'vchip') {
    const chipText =
      resolveTextNode(nodeConfig.text, model) ||
      (meta.evaluated.text ? String(meta.evaluated.text) : '')
    const sizeProp =
      meta.evaluated.size === 'x-small' || meta.evaluated.size === 'small' ? 'sm' : 'md'
    return h(
      UiBadge,
      {
        variant: mapBadgeVariant(meta.evaluated.color),
        size: sizeProp,
        style: inlineStyle,
      },
      () => (chipText ? chipText : renderChildren(nodeConfig.content, model))
    )
  }

  // 11. Safe Plain HTML Tags (div, span, p, section, label, strong, small, code, pre)
  const allowedHtmlTags = new Set([
    'div',
    'span',
    'p',
    'section',
    'label',
    'strong',
    'em',
    'small',
    'code',
    'pre',
    'ul',
    'ol',
    'li',
    'h3',
    'h4',
    'h5',
  ])
  const safeTag = allowedHtmlTags.has(normalizedTag) ? normalizedTag : 'div'

  if (nodeConfig.html) {
    const rawHtmlStr = isString(nodeConfig.html)
      ? resolveTextNode(nodeConfig.html, model)
      : String(getByPath(model, String(nodeConfig.html)) ?? '')
    return h(safeTag, {
      ...meta.extraEvents,
      class: mappedClass || undefined,
      style: inlineStyle,
      innerHTML: sanitizeHtml(rawHtmlStr),
    })
  }

  const textVal = resolveTextNode(nodeConfig.text, model)
  return h(
    safeTag,
    {
      ...meta.extraEvents,
      class: mappedClass || undefined,
      style: inlineStyle,
    },
    textVal ? textVal : renderChildren(nodeConfig.content, model)
  )
}

const RenderRoot = (): VNode | null => {
  if (!props.config) {
    return null
  }
  return renderNode(props.config, props.model)
}
</script>

<template>
  <div class="fr-root">
    <RenderRoot />
  </div>
</template>

<style scoped>
.fr-root {
  width: 100%;
  min-width: 0;
  color: var(--text-primary);
}

.fr-root :deep(.fr-card) {
  width: 100%;
  min-width: 0;
}

.fr-root :deep(.fr-card-body) {
  display: flex;
  flex-direction: column;
  gap: 18px;
  width: 100%;
  min-width: 0;
}

.fr-root :deep(.fr-card-title) {
  font-size: 1rem;
  font-weight: 600;
  color: var(--text-primary);
  margin-bottom: 6px;
}

.fr-root :deep(.fr-card-subtitle) {
  font-size: 0.8125rem;
  color: var(--text-secondary);
  margin-bottom: 10px;
}

.fr-root :deep(.fr-card-actions) {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: flex-end;
  gap: 10px;
  margin-top: 8px;
}

.fr-root :deep(.fr-row) {
  display: grid;
  grid-template-columns: repeat(12, minmax(0, 1fr));
  gap: 14px;
  align-items: start;
  width: 100%;
  min-width: 0;
}

.fr-root :deep(.fr-col) {
  grid-column: span var(--fr-cols, 12) / span var(--fr-cols, 12);
  min-width: 0;
}

@media (min-width: 600px) {
  .fr-root :deep(.fr-col) {
    grid-column: span var(--fr-sm, 12) / span var(--fr-sm, 12);
  }
}

@media (min-width: 900px) {
  .fr-root :deep(.fr-col) {
    grid-column: span var(--fr-md, 12) / span var(--fr-md, 12);
  }
}

@media (min-width: 1200px) {
  .fr-root :deep(.fr-col) {
    grid-column: span var(--fr-lg, 12) / span var(--fr-lg, 12);
  }
}

.fr-root :deep(.fr-section-heading) {
  display: flex;
  align-items: center;
  gap: 8px;
  font-size: 0.875rem;
  font-weight: 600;
  letter-spacing: 0.01em;
  color: var(--text-primary);
  margin: 2px 0;
}

.fr-root :deep(.fr-section-heading)::before {
  content: '';
  display: inline-block;
  width: 3px;
  height: 14px;
  border-radius: 999px;
  background: var(--accent-primary);
  flex-shrink: 0;
}

.fr-root :deep(.fr-text-muted) {
  font-size: 0.8125rem;
  color: var(--text-secondary);
}

.fr-root :deep(.fr-mb-sm) {
  margin-bottom: 2px;
}

.fr-root :deep(.fr-divider) {
  border: 0;
  border-top: 1px solid var(--border-subtle);
  margin: 4px 0;
  width: 100%;
}

.fr-root :deep(.fr-control-wrap) {
  width: 100%;
  min-width: 0;
}

.fr-root :deep(.fr-switch-tile) {
  display: flex;
  align-items: center;
  min-height: 48px;
  padding: 8px 12px;
  border-radius: var(--radius-md, 12px);
  background: var(--bg-subtle);
  border: 1px solid var(--border-subtle);
  transition: border-color 0.18s ease, background-color 0.18s ease;
}

.fr-root :deep(.fr-switch-tile:hover) {
  border-color: var(--border-default);
  background: var(--bg-hover);
}

.fr-root :deep(.fr-alert) {
  display: flex;
  align-items: flex-start;
  gap: 10px;
  padding: 12px 14px;
  border-radius: var(--radius-md, 12px);
  border: 1px solid var(--border-subtle);
  background: var(--bg-subtle);
  font-size: 0.875rem;
  line-height: 1.5;
}

.fr-root :deep(.fr-alert--info) {
  background: var(--color-info-soft);
  border-color: var(--color-info);
  color: var(--text-primary);
}

.fr-root :deep(.fr-alert--warning) {
  background: var(--color-warning-soft);
  border-color: var(--color-warning);
  color: var(--text-primary);
}

.fr-root :deep(.fr-alert--error) {
  background: var(--color-danger-soft);
  border-color: var(--color-danger);
  color: var(--text-primary);
}

.fr-root :deep(.fr-alert--success) {
  background: var(--color-success-soft);
  border-color: var(--color-success);
  color: var(--text-primary);
}

.fr-root :deep(.fr-alert-icon) {
  flex-shrink: 0;
  margin-top: 2px;
}

.fr-root :deep(.fr-alert-content) {
  flex: 1;
  min-width: 0;
}

.fr-root :deep(.fr-alert-title) {
  font-weight: 600;
  margin-bottom: 2px;
}

.fr-root :deep(.fr-alert-text) {
  overflow-wrap: anywhere;
}

.fr-root :deep(.fr-combobox-field) {
  display: flex;
  flex-direction: column;
  gap: 6px;
  width: 100%;
  min-width: 0;
}

.fr-root :deep(.fr-field-label) {
  font-size: 0.8125rem;
  font-weight: 500;
  color: var(--text-secondary);
}

.fr-root :deep(.fr-combobox-box) {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 6px;
  min-height: 44px;
  padding: 6px 10px;
  border-radius: var(--radius-md, 12px);
  background: var(--bg-input);
  border: 1px solid var(--border-default);
  transition: border-color 0.18s ease;
}

.fr-root :deep(.fr-combobox-box:focus-within) {
  border-color: var(--border-focus);
}

.fr-root :deep(.fr-combobox-box.is-disabled) {
  opacity: 0.6;
  pointer-events: none;
}

.fr-root :deep(.fr-tag-chip) {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  max-width: 100%;
  padding: 3px 8px;
  border-radius: 999px;
  background: var(--accent-primary-soft);
  color: var(--accent-primary);
  font-size: 0.8125rem;
  font-weight: 500;
}

.fr-root :deep(.fr-tag-text) {
  overflow-wrap: anywhere;
}

.fr-root :deep(.fr-tag-remove) {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 18px;
  height: 18px;
  border: 0;
  border-radius: 50%;
  background: transparent;
  color: currentColor;
  cursor: pointer;
  padding: 0;
  font-size: 0.875rem;
  line-height: 1;
}

.fr-root :deep(.fr-tag-remove:hover) {
  background: var(--bg-hover);
}

.fr-root :deep(.fr-combobox-input) {
  flex: 1 1 120px;
  min-width: 90px;
  min-height: 30px;
  border: 0;
  outline: none;
  background: transparent;
  color: var(--text-primary);
  font-size: 0.875rem;
}

.fr-root :deep(.fr-field-hint) {
  margin: 0;
  font-size: 0.75rem;
  color: var(--text-muted);
  line-height: 1.4;
}

@media (prefers-reduced-motion: reduce) {
  .fr-root :deep(.fr-switch-tile),
  .fr-root :deep(.fr-combobox-box) {
    transition: none;
  }
}
</style>
