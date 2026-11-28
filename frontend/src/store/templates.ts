import { defineStore } from 'pinia'
import http from '@/common/axiosConfig'
import { ref } from 'vue'
import { useToastNotify } from '@/store/ui'
import { copyToClipboard } from '@/common/utils'

const toast = useToastNotify()

export interface IMessageTemplate {
  id: string
  name: string
  content: string
  title: string
  image: string
  url: string
  targets: string
}

export const useTemplatesStore = defineStore('templates', () => {
  const templates = ref<Record<string, IMessageTemplate>>({})
  const loading = ref(false)

  // 获取所有模板
  const fetchTemplates = async () => {
    loading.value = true
    try {
      const response = await http.get('/admin/templates')
      templates.value = response.data || {}
    } catch (error: any) {
      console.error('获取模板列表失败:', error)
      toast.error(error?.response?.data?.msg || '获取模板列表失败')
      throw error
    } finally {
      loading.value = false
    }
  }

  // 获取单个模板
  const getTemplate = async (templateId: string) => {
    try {
      const response = await http.get(`/admin/templates/${encodeURIComponent(templateId)}`)
      return response.data
    } catch (error: any) {
      console.error('获取模板失败:', error)
      toast.error(error?.response?.data?.msg || '获取模板失败')
      throw error
    }
  }

  // 创建模板
  const createTemplate = async (templateData: IMessageTemplate) => {
    loading.value = true
    let bizFailed = false
    try {
      const response = await http.post('/admin/templates', templateData)
      if (response.code === 0) {
        templates.value[templateData.id] = templateData
        await fetchTemplates()
        toast.success(`模板 ${templateData.name} 创建成功`)
        return response.data
      }
      bizFailed = true
      const errMsg = response.msg || '创建模板失败'
      toast.error(errMsg)
      throw new Error(errMsg)
    } catch (error: any) {
      if (!bizFailed) {
        console.error('创建模板失败:', error)
        if (error.response?.status === 409) {
          toast.error(error?.response?.data?.msg || '模板ID已存在')
        } else {
          toast.error(error?.response?.data?.msg || '创建模板失败')
        }
      }
      throw error
    } finally {
      loading.value = false
    }
  }

  // 更新模板
  const updateTemplate = async (templateId: string, templateData: IMessageTemplate) => {
    loading.value = true
    let bizFailed = false
    try {
      const response = await http.request({
        method: 'PUT',
        url: `/admin/templates/${encodeURIComponent(templateId)}`,
        data: templateData,
      })
      if (response.code === 0) {
        templates.value[templateId] = templateData
        await fetchTemplates()
        toast.success(`模板 ${templateData.name} 更新成功`)
        return response.data
      }
      bizFailed = true
      const errMsg = response.msg || '更新模板失败'
      toast.error(errMsg)
      throw new Error(errMsg)
    } catch (error: any) {
      if (!bizFailed) {
        console.error('更新模板失败:', error)
        toast.error(error?.response?.data?.msg || '更新模板失败')
      }
      throw error
    } finally {
      loading.value = false
    }
  }

  // 删除模板
  const deleteTemplate = async (templateId: string) => {
    loading.value = true
    let bizFailed = false
    try {
      const response = await http.delete(`/admin/templates/${encodeURIComponent(templateId)}`)

      if (response.code === 0) {
        delete templates.value[templateId]
        await fetchTemplates()
        toast.success(`模板 ${templateId} 删除成功`)
        return response.data
      }
      bizFailed = true
      const errMsg = response.msg || '删除模板失败'
      toast.error(errMsg)
      throw new Error(errMsg)
    } catch (error: any) {
      if (!bizFailed) {
        console.error('删除模板失败:', error)
        toast.error(error?.response?.data?.msg || '删除模板失败')
      }
      throw error
    } finally {
      loading.value = false
    }
  }

  // 获取模板选项列表（用于下拉选择）
  const getTemplateOptions = () => {
    return Object.entries(templates.value).map(([id, template]) => ({
      value: id,
      title: template.name,
      subtitle: `ID: ${id}`,
    }))
  }

  // 预览模板渲染结果（支持 {{.var}}、{{if .var}}...{{else}}...{{end}} 以及 upper / lower / trim 管道过滤器）
  const escapeRegExp = (str: string) => str.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')

  const applyFilter = (val: string, filterName: string): string => {
    switch (filterName) {
      case 'upper':
        return val.toUpperCase()
      case 'lower':
        return val.toLowerCase()
      case 'trim':
        return val.trim()
      default:
        return val
    }
  }

  const previewTemplate = (templateContent: string, data: Record<string, any>) => {
    if (!templateContent) {
      return ''
    }
    try {
      let preview = templateContent

      const variables: Record<string, any> = {
        title: data.title ?? '示例标题',
        content: data.content ?? '示例内容',
        level: data.level ?? 'info',
        message: data.message ?? '示例消息',
        timestamp: data.timestamp ?? new Date().toLocaleString('zh-CN'),
        image: data.image ?? '',
        url: data.url ?? '',
        ...data,
      }

      // 1. 先处理条件块 {{if .field}}...{{else}}...{{end}} 与 {{if .field}}...{{end}}
      Object.entries(variables).forEach(([key, value]) => {
        const escapedKey = escapeRegExp(key)
        const isTruthy = Boolean(value && String(value).trim() !== '')
        const ifElseRegex = new RegExp(
          `\\{\\{\\s*if\\s+\\.${escapedKey}\\s*\\}\\}([\\s\\S]*?)\\{\\{\\s*else\\s*\\}\\}([\\s\\S]*?)\\{\\{\\s*end\\s*\\}\\}`,
          'g'
        )
        preview = preview.replace(ifElseRegex, (_, truthyBranch, falsyBranch) =>
          isTruthy ? truthyBranch : falsyBranch
        )

        const ifRegex = new RegExp(
          `\\{\\{\\s*if\\s+\\.${escapedKey}\\s*\\}\\}([\\s\\S]*?)\\{\\{\\s*end\\s*\\}\\}`,
          'g'
        )
        preview = preview.replace(ifRegex, (_, truthyBranch) => (isTruthy ? truthyBranch : ''))
      })

      // 清理未匹配的未知变量 if 块
      preview = preview.replace(
        /\{\{\s*if\s+\.(\w+)\s*\}\}([\s\S]*?)\{\{\s*else\s*\}\}([\s\S]*?)\{\{\s*end\s*\}\}/g,
        '$3'
      )
      preview = preview.replace(/\{\{\s*if\s+\.(\w+)\s*\}\}([\s\S]*?)\{\{\s*end\s*\}\}/g, '')

      // 2. 处理带管道过滤器的表达式 {{ .key | filter1 | filter2 }}
      preview = preview.replace(
        /\{\{\s*\.([a-zA-Z0-9_]+)((?:\s*\|\s*[a-zA-Z0-9_]+)+)\s*\}\}/g,
        (match, key, pipePart: string) => {
          if (!(key in variables)) {
            return match
          }
          let result = String(variables[key] ?? '')
          const filters = pipePart
            .split('|')
            .map((f) => f.trim())
            .filter(Boolean)
          for (const f of filters) {
            result = applyFilter(result, f)
          }
          return result
        }
      )

      // 3. 处理基础变量替换 {{ .key }}
      Object.entries(variables).forEach(([key, value]) => {
        const escapedKey = escapeRegExp(key)
        const regex = new RegExp(`\\{\\{\\s*\\.${escapedKey}\\s*\\}\\}`, 'g')
        preview = preview.replace(regex, String(value ?? ''))
      })

      return preview
    } catch (error) {
      console.error('模板预览失败:', error)
      return '模板预览失败'
    }
  }

  // 分享模板到剪贴板
  const shareTemplateToClipboard = async (template: IMessageTemplate) => {
    try {
      const exportData = {
        version: '1.0',
        exportTime: new Date().toISOString(),
        exportType: 'single',
        templates: [template],
      }

      const jsonString = JSON.stringify(exportData, null, 2)
      const success = await copyToClipboard(jsonString)

      if (success) {
        toast.success(`模板 "${template.name}" 已分享到剪贴板`)
      } else {
        toast.error('分享到剪贴板失败')
      }
    } catch (error: any) {
      console.error('分享模板失败:', error)
      toast.error('分享模板失败')
    }
  }

  // 生成随机ID
  const generateRandomId = (baseName: string = 'template'): string => {
    const timestamp = Date.now().toString(36)
    const randomStr = Math.random().toString(36).substring(2, 8)
    let newId = `${baseName}_${timestamp}_${randomStr}`

    let counter = 1
    const originalId = newId
    while (templates.value[newId]) {
      newId = `${originalId}_${counter}`
      counter++
    }

    return newId
  }

  // 批量导入模板
  const importTemplates = async (
    templatesToImport: IMessageTemplate[],
    overwrite: boolean = false,
    generateNewIds: boolean = false
  ) => {
    loading.value = true
    let successCount = 0
    let skipCount = 0
    let errorCount = 0
    let renamedCount = 0

    try {
      for (const template of templatesToImport) {
        try {
          const exists = templates.value[template.id]
          const templateToImport = { ...template }

          if (exists) {
            if (overwrite) {
              await updateTemplate(template.id, templateToImport)
              successCount++
            } else if (generateNewIds) {
              const newId = generateRandomId(template.id.replace(/[^a-zA-Z0-9_-]/g, ''))
              templateToImport.id = newId
              await createTemplate(templateToImport)
              successCount++
              renamedCount++
            } else {
              skipCount++
              continue
            }
          } else {
            await createTemplate(templateToImport)
            successCount++
          }
        } catch (error) {
          console.error(`导入模板 ${template.id} 失败:`, error)
          errorCount++
        }
      }

      if (successCount > 0) {
        let message = `成功导入 ${successCount} 个模板`
        if (renamedCount > 0) {
          message += `，其中 ${renamedCount} 个模板使用了新的ID`
        }
        if (skipCount > 0) {
          message += `，跳过 ${skipCount} 个已存在的模板`
        }
        toast.success(message)
      }

      if (errorCount > 0) {
        toast.error(`${errorCount} 个模板导入失败`)
      }

      if (successCount === 0 && skipCount > 0) {
        toast.info(`跳过了 ${skipCount} 个已存在的模板`)
      }
    } catch (error: any) {
      console.error('批量导入模板失败:', error)
      toast.error('批量导入模板失败')
      throw error
    } finally {
      loading.value = false
    }
  }

  return {
    templates,
    loading,
    fetchTemplates,
    getTemplate,
    createTemplate,
    updateTemplate,
    deleteTemplate,
    getTemplateOptions,
    previewTemplate,
    shareTemplateToClipboard,
    importTemplates,
  }
})
