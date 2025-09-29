<template>
  <div class="px-4 sm:px-0">
    <div class="mb-6">
      <h1 class="text-2xl font-bold text-gray-900">Export ข้อมูล</h1>
      <p class="mt-2 text-gray-600">ส่งออกข้อมูลโปรโมชั่นในรูปแบบ CSV หรือ JSON</p>
    </div>

    <div class="card">
      <form @submit.prevent="exportData" class="space-y-6">
        <div class="grid grid-cols-1 md:grid-cols-2 gap-6">
          <div>
            <label class="block text-sm font-medium text-gray-700 mb-2">
              รูปแบบไฟล์
            </label>
            <select v-model="exportOptions.format" class="form-select">
              <option value="csv">CSV (.csv)</option>
              <option value="json">JSON (.json)</option>
            </select>
          </div>

          <div>
            <label class="block text-sm font-medium text-gray-700 mb-2">
              หมวดหมู่ (ไม่บังคับ)
            </label>
            <select v-model="exportOptions.category" class="form-select">
              <option value="">ทั้งหมด</option>
              <option v-for="category in categories" :key="category" :value="category">
                {{ category }}
              </option>
            </select>
          </div>

          <div>
            <label class="block text-sm font-medium text-gray-700 mb-2">
              วันที่เริ่มต้น (ไม่บังคับ)
            </label>
            <input
              v-model="exportOptions.start_date"
              type="date"
              class="form-input"
            />
          </div>

          <div>
            <label class="block text-sm font-medium text-gray-700 mb-2">
              วันที่สิ้นสุด (ไม่บังคับ)
            </label>
            <input
              v-model="exportOptions.end_date"
              type="date"
              class="form-input"
            />
          </div>
        </div>

        <div class="bg-blue-50 p-4 rounded-lg">
          <h3 class="text-sm font-medium text-blue-900 mb-2">ข้อมูลที่จะ Export</h3>
          <ul class="text-sm text-blue-700 space-y-1">
            <li>• เบอร์มือถือ</li>
            <li>• หมวดหมู่</li>
            <li>• ค่ายมือถือ</li>
            <li>• โปรโมชั่น</li>
            <li>• ราคา</li>
            <li>• วันที่สมัครโปร</li>
            <li>• วันหมดอายุโปร</li>
            <li>• วันหมดอายุซิม</li>
          </ul>
        </div>

        <div class="flex justify-end space-x-4">
          <button
            type="button"
            @click="resetForm"
            class="btn-secondary"
          >
            รีเซ็ต
          </button>
          <button
            type="submit"
            :disabled="exporting"
            class="btn-primary disabled:opacity-50"
          >
            {{ exporting ? 'กำลัง Export...' : '📥 Export ข้อมูล' }}
          </button>
        </div>
      </form>

      <!-- Export History (Mock) -->
      <div class="mt-8 pt-6 border-t border-gray-200">
        <h3 class="text-lg font-medium text-gray-900 mb-4">ประวัติการ Export</h3>
        <div class="bg-gray-50 rounded-lg p-4">
          <p class="text-sm text-gray-600 text-center">
            ยังไม่มีประวัติการ Export
          </p>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
const { exportSubscriptions, getCategories } = useApi()

const exportOptions = ref({
  format: 'csv',
  category: '',
  start_date: '',
  end_date: ''
})

const categories = ref([])
const exporting = ref(false)

const loadCategories = async () => {
  try {
    categories.value = await getCategories()
  } catch (error) {
    console.error('Error loading categories:', error)
  }
}

const exportData = async () => {
  exporting.value = true
  try {
    const options = { ...exportOptions.value }

    // Remove empty values
    Object.keys(options).forEach(key => {
      if (!options[key]) {
        delete options[key]
      }
    })

    const blob = await exportSubscriptions(options)

    // Create download link
    const url = window.URL.createObjectURL(blob)
    const link = document.createElement('a')
    link.href = url

    const now = new Date()
    const timestamp = now.toISOString().split('T')[0]
    const filename = `subscriptions_${timestamp}.${exportOptions.value.format}`

    link.setAttribute('download', filename)
    document.body.appendChild(link)
    link.click()
    link.remove()
    window.URL.revokeObjectURL(url)

    alert(`Export เสร็จสิ้น! ไฟล์: ${filename}`)
  } catch (error) {
    console.error('Error exporting data:', error)
    alert('เกิดข้อผิดพลาดในการ Export ข้อมูล')
  } finally {
    exporting.value = false
  }
}

const resetForm = () => {
  exportOptions.value = {
    format: 'csv',
    category: '',
    start_date: '',
    end_date: ''
  }
}

onMounted(() => {
  loadCategories()
})
</script>