<template>
  <div class="rich-editor">
    <div class="editor-toolbar">
      <el-button-group>
        <el-button size="small" @click="execCommand('bold')">
          <el-icon><Bold /></el-icon>
        </el-button>
        <el-button size="small" @click="execCommand('italic')">
          <el-icon><Italic /></el-icon>
        </el-button>
        <el-button size="small" @click="execCommand('underline')">
          <el-icon><Underline /></el-icon>
        </el-button>
      </el-button-group>
      
      <el-button-group>
        <el-button size="small" @click="execCommand('justifyLeft')">
          <el-icon><AlignLeft /></el-icon>
        </el-button>
        <el-button size="small" @click="execCommand('justifyCenter')">
          <el-icon><AlignCenter /></el-icon>
        </el-button>
        <el-button size="small" @click="execCommand('justifyRight')">
          <el-icon><AlignRight /></el-icon>
        </el-button>
      </el-button-group>
      
      <el-button-group>
        <el-button size="small" @click="execCommand('insertUnorderedList')">
          <el-icon><List /></el-icon>
        </el-button>
        <el-button size="small" @click="execCommand('insertOrderedList')">
          <el-icon><Numbered /></el-icon>
        </el-button>
      </el-button-group>
      
      <el-button size="small" @click="insertLink">
        <el-icon><Link /></el-icon>
      </el-button>
      
      <el-upload
        :action="uploadAction"
        :headers="uploadHeaders"
        :show-file-list="false"
        :before-upload="beforeUpload"
        :on-success="handleUploadSuccess"
        accept="image/*"
        style="display: inline-block"
      >
        <el-button size="small">
          <el-icon><Picture /></el-icon>
        </el-button>
      </el-upload>
    </div>
    
    <div
      ref="editorRef"
      class="editor-content"
      contenteditable
      @input="handleInput"
      @paste="handlePaste"
      v-html="modelValue"
    />
  </div>
</template>

<script setup>
import { ref, onMounted, watch } from 'vue'
import { ElMessage } from 'element-plus'
import {
  Bold,
  Italic,
  Underline,
  AlignLeft,
  AlignCenter,
  AlignRight,
  List,
  Numbered,
  Link,
  Picture
} from '@element-plus/icons-vue'
import { useAuthStore } from '@/stores/auth'

const props = defineProps({
  modelValue: {
    type: String,
    default: ''
  },
  placeholder: {
    type: String,
    default: '请输入内容...'
  }
})

const emit = defineEmits(['update:modelValue'])

const authStore = useAuthStore()
const editorRef = ref()

const uploadAction = '/api/upload/image'
const uploadHeaders = {
  Authorization: `Bearer ${authStore.token}`
}

// 执行编辑命令
const execCommand = (command, value = null) => {
  document.execCommand(command, false, value)
  editorRef.value?.focus()
  handleInput()
}

// 插入链接
const insertLink = () => {
  const url = prompt('请输入链接地址:')
  if (url) {
    execCommand('createLink', url)
  }
}

// 处理输入
const handleInput = () => {
  const content = editorRef.value?.innerHTML || ''
  emit('update:modelValue', content)
}

// 处理粘贴
const handlePaste = (event) => {
  event.preventDefault()
  const text = event.clipboardData.getData('text/plain')
  document.execCommand('insertText', false, text)
  handleInput()
}

// 图片上传前检查
const beforeUpload = (file) => {
  const isImage = file.type.startsWith('image/')
  const isLt2M = file.size / 1024 / 1024 < 2
  
  if (!isImage) {
    ElMessage.error('只能上传图片文件!')
    return false
  }
  if (!isLt2M) {
    ElMessage.error('图片大小不能超过 2MB!')
    return false
  }
  return true
}

// 图片上传成功
const handleUploadSuccess = (response) => {
  if (response.success) {
    const img = `<img src="${response.data.url}" alt="image" style="max-width: 100%; height: auto;" />`
    document.execCommand('insertHTML', false, img)
    handleInput()
    ElMessage.success('图片插入成功')
  } else {
    ElMessage.error(response.message || '图片上传失败')
  }
}

// 监听内容变化
watch(() => props.modelValue, (newValue) => {
  if (editorRef.value && editorRef.value.innerHTML !== newValue) {
    editorRef.value.innerHTML = newValue || ''
  }
})

onMounted(() => {
  if (editorRef.value) {
    editorRef.value.innerHTML = props.modelValue || ''
    
    // 设置占位符
    if (!props.modelValue) {
      editorRef.value.setAttribute('data-placeholder', props.placeholder)
    }
  }
})
</script>

<style scoped>
.rich-editor {
  border: 1px solid #dcdfe6;
  border-radius: 4px;
  overflow: hidden;
}

.editor-toolbar {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 8px 12px;
  background: #f5f7fa;
  border-bottom: 1px solid #dcdfe6;
  flex-wrap: wrap;
}

.editor-content {
  min-height: 200px;
  padding: 12px;
  outline: none;
  line-height: 1.6;
  font-size: 14px;
}

.editor-content:empty::before {
  content: attr(data-placeholder);
  color: #c0c4cc;
  pointer-events: none;
}

.editor-content img {
  max-width: 100%;
  height: auto;
  border-radius: 4px;
}

.editor-content a {
  color: #409eff;
  text-decoration: none;
}

.editor-content a:hover {
  text-decoration: underline;
}

.editor-content ul,
.editor-content ol {
  padding-left: 20px;
}

.editor-content blockquote {
  border-left: 4px solid #dcdfe6;
  padding-left: 12px;
  margin: 12px 0;
  color: #666;
}

.editor-content pre {
  background: #f5f7fa;
  padding: 12px;
  border-radius: 4px;
  overflow-x: auto;
  font-family: 'Courier New', monospace;
}

.editor-content code {
  background: #f5f7fa;
  padding: 2px 4px;
  border-radius: 2px;
  font-family: 'Courier New', monospace;
  font-size: 12px;
}
</style>