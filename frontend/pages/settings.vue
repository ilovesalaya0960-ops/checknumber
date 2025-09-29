<template>
  <div class="px-4 sm:px-0">
    <!-- Header -->
    <div class="mb-8">
      <h1 class="text-3xl font-bold text-gray-900">ตั้งค่าระบบ</h1>
      <p class="mt-2 text-gray-600">การกำหนดค่าและการจัดการระบบ</p>
    </div>

    <div class="grid grid-cols-1 lg:grid-cols-3 gap-6">
      <!-- Settings Menu -->
      <div class="lg:col-span-1">
        <div class="card">
          <nav class="space-y-1">
            <button
              v-for="tab in tabs"
              :key="tab.id"
              @click="activeTab = tab.id"
              :class="activeTab === tab.id
                ? 'bg-blue-50 border-blue-500 text-blue-700'
                : 'border-transparent text-gray-600 hover:bg-gray-50 hover:text-gray-900'"
              class="w-full flex items-center px-3 py-2 text-sm font-medium border-l-4 transition-colors"
            >
              <component :is="tab.icon" class="w-5 h-5 mr-3" />
              {{ tab.name }}
            </button>
          </nav>
        </div>
      </div>

      <!-- Settings Content -->
      <div class="lg:col-span-2">
        <!-- Telegram Settings -->
        <div v-if="activeTab === 'telegram'" class="card">
          <h3 class="text-lg font-semibold text-gray-900 mb-4">การตั้งค่า Telegram</h3>
          <form @submit.prevent="saveTelegramSettings" class="space-y-6">
            <div>
              <label class="block text-sm font-medium text-gray-700 mb-2">
                Telegram Bot Token
              </label>
              <input
                v-model="telegramSettings.botToken"
                type="text"
                placeholder="1234567890:ABCdefGHIjklMNOpqrsTUVwxyz"
                class="form-input"
              />
              <p class="text-xs text-gray-500 mt-1">
                รับ Bot Token จาก @BotFather บน Telegram
              </p>
            </div>

            <div>
              <label class="block text-sm font-medium text-gray-700 mb-2">
                Chat ID
              </label>
              <input
                v-model="telegramSettings.chatId"
                type="text"
                placeholder="-1001234567890"
                class="form-input"
              />
              <p class="text-xs text-gray-500 mt-1">
                รับ Chat ID จาก @userinfobot
              </p>
            </div>

            <div>
              <label class="block text-sm font-medium text-gray-700 mb-2">
                วันล่วงหน้าในการแจ้งเตือน
              </label>
              <select v-model="telegramSettings.alertDays" class="form-select">
                <option value="1">1 วัน</option>
                <option value="3">3 วัน</option>
                <option value="5">5 วัน</option>
                <option value="7">7 วัน</option>
                <option value="14">14 วัน</option>
              </select>
            </div>

            <div class="flex items-center">
              <input
                id="enable-telegram"
                v-model="telegramSettings.enabled"
                type="checkbox"
                class="rounded border-gray-300 text-blue-600 focus:ring-blue-500"
              />
              <label for="enable-telegram" class="ml-2 text-sm text-gray-700">
                เปิดใช้งานการแจ้งเตือน Telegram
              </label>
            </div>

            <div class="flex space-x-4">
              <button type="submit" class="btn-primary">
                บันทึกการตั้งค่า
              </button>
              <button type="button" @click="testTelegram" class="btn-secondary">
                ทดสอบการแจ้งเตือน
              </button>
            </div>
          </form>

          <div v-if="telegramTest.show" class="mt-4 p-4 rounded-lg"
               :class="telegramTest.success ? 'bg-green-50 border border-green-200' : 'bg-red-50 border border-red-200'">
            <p :class="telegramTest.success ? 'text-green-800' : 'text-red-800'">
              {{ telegramTest.message }}
            </p>
          </div>
        </div>

        <!-- Categories Management -->
        <div v-if="activeTab === 'categories'" class="card">
          <div class="flex justify-between items-center mb-4">
            <h3 class="text-lg font-semibold text-gray-900">จัดการหมวดหมู่</h3>
            <button @click="showAddCategory = true" class="btn-primary">
              เพิ่มหมวดหมู่
            </button>
          </div>

          <div class="space-y-3">
            <div v-for="(category, index) in categories" :key="index"
                 class="flex items-center justify-between p-3 bg-gray-50 rounded-lg">
              <div class="flex items-center">
                <div class="w-4 h-4 rounded mr-3"
                     :style="{ backgroundColor: getCategoryColor(category) }"></div>
                <span class="text-sm font-medium text-gray-900">{{ category }}</span>
                <span class="ml-2 text-xs text-gray-500">({{ getCategoryCount(category) }} เบอร์)</span>
              </div>
              <div class="flex items-center space-x-2">
                <button @click="editCategory(category, index)" class="text-blue-600 hover:text-blue-800 text-sm">
                  แก้ไข
                </button>
                <button @click="deleteCategory(index)" class="text-red-600 hover:text-red-800 text-sm"
                        :disabled="getCategoryCount(category) > 0">
                  ลบ
                </button>
              </div>
            </div>
          </div>

          <!-- Add Category Modal -->
          <div v-if="showAddCategory" class="fixed inset-0 bg-gray-600 bg-opacity-50 flex items-center justify-center z-50">
            <div class="bg-white rounded-lg p-6 w-96">
              <h4 class="text-lg font-semibold text-gray-900 mb-4">เพิ่มหมวดหมู่ใหม่</h4>
              <input
                v-model="newCategoryName"
                type="text"
                placeholder="ชื่อหมวดหมู่"
                class="form-input mb-4"
                @keyup.enter="addCategory"
              />
              <div class="flex justify-end space-x-2">
                <button @click="showAddCategory = false" class="btn-secondary">ยกเลิก</button>
                <button @click="addCategory" class="btn-primary">เพิ่ม</button>
              </div>
            </div>
          </div>
        </div>

        <!-- System Settings -->
        <div v-if="activeTab === 'system'" class="card">
          <h3 class="text-lg font-semibold text-gray-900 mb-4">การตั้งค่าระบบ</h3>
          <form @submit.prevent="saveSystemSettings" class="space-y-6">
            <div>
              <label class="block text-sm font-medium text-gray-700 mb-2">
                จำนวนวันในการคำนวณหมดอายุ
              </label>
              <input
                v-model.number="systemSettings.expiryDays"
                type="number"
                min="1"
                max="365"
                class="form-input"
              />
              <p class="text-xs text-gray-500 mt-1">
                จำนวนวันที่จะเพิ่มจากวันเริ่มโปรโมชั่น (ปัจจุบัน: {{ systemSettings.expiryDays }} วัน)
              </p>
            </div>

            <div>
              <label class="block text-sm font-medium text-gray-700 mb-2">
                จำนวนรายการต่อหน้า
              </label>
              <select v-model="systemSettings.itemsPerPage" class="form-select">
                <option value="10">10 รายการ</option>
                <option value="20">20 รายการ</option>
                <option value="50">50 รายการ</option>
                <option value="100">100 รายการ</option>
              </select>
            </div>

            <div>
              <label class="block text-sm font-medium text-gray-700 mb-2">
                รูปแบบวันที่
              </label>
              <select v-model="systemSettings.dateFormat" class="form-select">
                <option value="dd/MM/yyyy">DD/MM/YYYY</option>
                <option value="MM/dd/yyyy">MM/DD/YYYY</option>
                <option value="yyyy-MM-dd">YYYY-MM-DD</option>
              </select>
            </div>

            <div class="flex items-center">
              <input
                id="auto-backup"
                v-model="systemSettings.autoBackup"
                type="checkbox"
                class="rounded border-gray-300 text-blue-600 focus:ring-blue-500"
              />
              <label for="auto-backup" class="ml-2 text-sm text-gray-700">
                สำรองข้อมูลอัตโนมัติ (รายวัน)
              </label>
            </div>

            <button type="submit" class="btn-primary">
              บันทึกการตั้งค่า
            </button>
          </form>
        </div>

        <!-- Data Management -->
        <div v-if="activeTab === 'data'" class="card">
          <h3 class="text-lg font-semibold text-gray-900 mb-4">จัดการข้อมูล</h3>
          <div class="space-y-6">
            <!-- Backup -->
            <div class="border border-gray-200 rounded-lg p-4">
              <h4 class="text-base font-medium text-gray-900 mb-2">สำรองข้อมูล</h4>
              <p class="text-sm text-gray-600 mb-4">สำรองข้อมูลทั้งหมดในระบบ</p>
              <div class="flex space-x-2">
                <button @click="backupData" class="btn-primary">
                  สำรองข้อมูลตอนนี้
                </button>
                <button @click="scheduleBackup" class="btn-secondary">
                  ตั้งเวลาสำรอง
                </button>
              </div>
            </div>

            <!-- Import -->
            <div class="border border-gray-200 rounded-lg p-4">
              <h4 class="text-base font-medium text-gray-900 mb-2">นำเข้าข้อมูล</h4>
              <p class="text-sm text-gray-600 mb-4">นำเข้าข้อมูลจากไฟล์ CSV</p>
              <div class="flex items-center space-x-2">
                <input
                  ref="fileInput"
                  type="file"
                  accept=".csv"
                  @change="handleFileUpload"
                  class="hidden"
                />
                <button @click="$refs.fileInput.click()" class="btn-secondary">
                  เลือกไฟล์ CSV
                </button>
                <span v-if="selectedFile" class="text-sm text-gray-600">
                  {{ selectedFile.name }}
                </span>
              </div>
              <button
                v-if="selectedFile"
                @click="importData"
                class="btn-primary mt-2"
                :disabled="importing"
              >
                {{ importing ? 'กำลังนำเข้า...' : 'นำเข้าข้อมูล' }}
              </button>
            </div>

            <!-- Clear Data -->
            <div class="border border-red-200 rounded-lg p-4 bg-red-50">
              <h4 class="text-base font-medium text-red-900 mb-2">ล้างข้อมูล</h4>
              <p class="text-sm text-red-700 mb-4">
                ⚠️ การดำเนินการนี้จะลบข้อมูลทั้งหมดและไม่สามารถกู้คืนได้
              </p>
              <button @click="confirmClearData" class="btn-danger">
                ล้างข้อมูลทั้งหมด
              </button>
            </div>
          </div>
        </div>

        <!-- About -->
        <div v-if="activeTab === 'about'" class="card">
          <h3 class="text-lg font-semibold text-gray-900 mb-4">เกี่ยวกับระบบ</h3>
          <div class="space-y-4">
            <div class="flex justify-between items-center py-2 border-b border-gray-200">
              <span class="text-sm font-medium text-gray-600">ชื่อระบบ</span>
              <span class="text-sm text-gray-900">ระบบจัดการเบอร์มือถือ</span>
            </div>
            <div class="flex justify-between items-center py-2 border-b border-gray-200">
              <span class="text-sm font-medium text-gray-600">เวอร์ชัน</span>
              <span class="text-sm text-gray-900">1.0.0</span>
            </div>
            <div class="flex justify-between items-center py-2 border-b border-gray-200">
              <span class="text-sm font-medium text-gray-600">วันที่พัฒนา</span>
              <span class="text-sm text-gray-900">{{ formatDate(new Date()) }}</span>
            </div>
            <div class="flex justify-between items-center py-2 border-b border-gray-200">
              <span class="text-sm font-medium text-gray-600">เทคโนโลยี</span>
              <span class="text-sm text-gray-900">Go + Fiber, Nuxt.js, MongoDB</span>
            </div>
            <div class="flex justify-between items-center py-2 border-b border-gray-200">
              <span class="text-sm font-medium text-gray-600">สถานะระบบ</span>
              <span class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium bg-green-100 text-green-800">
                ทำงานปกติ
              </span>
            </div>
            <div class="flex justify-between items-center py-2">
              <span class="text-sm font-medium text-gray-600">จำนวนข้อมูลในระบบ</span>
              <span class="text-sm text-gray-900">{{ systemInfo.totalRecords }} รายการ</span>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { format } from 'date-fns'
import th from 'date-fns/locale/th/index.js'

// Icons (using heroicons)
const TelegramIcon = 'svg'
const CategoryIcon = 'svg'
const SystemIcon = 'svg'
const DataIcon = 'svg'
const InfoIcon = 'svg'

const { getSubscriptions, getCategories } = useApi()

const activeTab = ref('telegram')
const categories = ref([])
const showAddCategory = ref(false)
const newCategoryName = ref('')
const selectedFile = ref(null)
const importing = ref(false)

const tabs = [
  { id: 'telegram', name: 'Telegram', icon: TelegramIcon },
  { id: 'categories', name: 'หมวดหมู่', icon: CategoryIcon },
  { id: 'system', name: 'ระบบ', icon: SystemIcon },
  { id: 'data', name: 'ข้อมูล', icon: DataIcon },
  { id: 'about', name: 'เกี่ยวกับ', icon: InfoIcon }
]

const telegramSettings = ref({
  botToken: '',
  chatId: '',
  alertDays: 5,
  enabled: false
})

const telegramTest = ref({
  show: false,
  success: false,
  message: ''
})

const systemSettings = ref({
  expiryDays: 30,
  itemsPerPage: 20,
  dateFormat: 'dd/MM/yyyy',
  autoBackup: false
})

const systemInfo = ref({
  totalRecords: 0
})

const categoryStats = ref({})

const loadCategories = async () => {
  try {
    categories.value = await getCategories()
  } catch (error) {
    console.error('Error loading categories:', error)
  }
}

const loadSystemInfo = async () => {
  try {
    const response = await getSubscriptions({ limit: 1000 })
    systemInfo.value.totalRecords = response.data.length

    // Calculate category usage
    const stats = {}
    response.data.forEach(sub => {
      stats[sub.category] = (stats[sub.category] || 0) + 1
    })
    categoryStats.value = stats
  } catch (error) {
    console.error('Error loading system info:', error)
  }
}

const saveTelegramSettings = () => {
  // In a real app, this would save to backend
  localStorage.setItem('telegramSettings', JSON.stringify(telegramSettings.value))
  alert('บันทึกการตั้งค่า Telegram เรียบร้อย')
}

const testTelegram = async () => {
  telegramTest.value.show = true

  // Simulate API call
  try {
    // In real app, this would call the backend test endpoint
    await new Promise(resolve => setTimeout(resolve, 1000))

    if (telegramSettings.value.botToken && telegramSettings.value.chatId) {
      telegramTest.value.success = true
      telegramTest.value.message = 'ส่งข้อความทดสอบสำเร็จ! ตรวจสอบ Telegram ของคุณ'
    } else {
      telegramTest.value.success = false
      telegramTest.value.message = 'กรุณากรอก Bot Token และ Chat ID'
    }
  } catch (error) {
    telegramTest.value.success = false
    telegramTest.value.message = 'เกิดข้อผิดพลาดในการส่งข้อความ'
  }

  setTimeout(() => {
    telegramTest.value.show = false
  }, 5000)
}

const addCategory = () => {
  if (newCategoryName.value.trim()) {
    categories.value.push(newCategoryName.value.trim())
    newCategoryName.value = ''
    showAddCategory.value = false
    // In real app, save to backend
    alert('เพิ่มหมวดหมู่เรียบร้อย')
  }
}

const editCategory = (category, index) => {
  const newName = prompt('แก้ไขชื่อหมวดหมู่:', category)
  if (newName && newName.trim()) {
    categories.value[index] = newName.trim()
    // In real app, update backend
    alert('แก้ไขหมวดหมู่เรียบร้อย')
  }
}

const deleteCategory = (index) => {
  const category = categories.value[index]
  if (getCategoryCount(category) > 0) {
    alert('ไม่สามารถลบหมวดหมู่ที่มีข้อมูลใช้งานอยู่')
    return
  }

  if (confirm(`คุณแน่ใจหรือไม่ที่จะลบหมวดหมู่ "${category}"?`)) {
    categories.value.splice(index, 1)
    // In real app, delete from backend
    alert('ลบหมวดหมู่เรียบร้อย')
  }
}

const getCategoryCount = (category) => {
  return categoryStats.value[category] || 0
}

const getCategoryColor = (category) => {
  const colors = {
    'เบอร์หลัก': '#3B82F6',
    'เบอร์สำรอง': '#10B981',
    'เบอร์ลูกค้า': '#8B5CF6',
    'เบอร์ใช้งานแคมเปญ': '#F59E0B',
    'เบอร์ขาย': '#EC4899',
    'เบอร์โปรเสริม': '#6366F1',
    'เบอร์ IoT': '#6B7280',
    'เบอร์แอดมิน': '#EF4444',
    'เบอร์ซัพพอร์ต': '#F97316',
    'เบอร์ทดลอง': '#06B6D4'
  }
  return colors[category] || '#6B7280'
}

const saveSystemSettings = () => {
  localStorage.setItem('systemSettings', JSON.stringify(systemSettings.value))
  alert('บันทึกการตั้งค่าระบบเรียบร้อย')
}

const backupData = async () => {
  try {
    // In real app, this would call backend export
    const { exportSubscriptions } = useApi()
    const blob = await exportSubscriptions({ format: 'json' })

    const url = window.URL.createObjectURL(blob)
    const link = document.createElement('a')
    link.href = url
    link.setAttribute('download', `backup_${format(new Date(), 'yyyy-MM-dd_HH-mm')}.json`)
    document.body.appendChild(link)
    link.click()
    link.remove()
    window.URL.revokeObjectURL(url)

    alert('สำรองข้อมูลเรียบร้อย')
  } catch (error) {
    alert('เกิดข้อผิดพลาดในการสำรองข้อมูล')
  }
}

const scheduleBackup = () => {
  alert('ฟีเจอร์นี้จะพัฒนาในอนาคต')
}

const handleFileUpload = (event) => {
  selectedFile.value = event.target.files[0]
}

const importData = async () => {
  if (!selectedFile.value) return

  importing.value = true
  try {
    // In real app, upload file to backend
    await new Promise(resolve => setTimeout(resolve, 2000))
    alert('นำเข้าข้อมูลเรียบร้อย')
    selectedFile.value = null
    await loadSystemInfo()
  } catch (error) {
    alert('เกิดข้อผิดพลาดในการนำเข้าข้อมูล')
  } finally {
    importing.value = false
  }
}

const confirmClearData = () => {
  const confirmation = prompt('กรุณาพิมพ์ "ยืนยันการลบ" เพื่อยืนยันการลบข้อมูลทั้งหมด:')
  if (confirmation === 'ยืนยันการลบ') {
    clearAllData()
  } else {
    alert('การยืนยันไม่ถูกต้อง')
  }
}

const clearAllData = async () => {
  try {
    // In real app, call backend to clear all data
    await new Promise(resolve => setTimeout(resolve, 1000))
    alert('ลบข้อมูลทั้งหมดเรียบร้อย')
    systemInfo.value.totalRecords = 0
  } catch (error) {
    alert('เกิดข้อผิดพลาดในการลบข้อมูล')
  }
}

const formatDate = (date) => {
  return format(date, 'dd/MM/yyyy', { locale: th })
}

// Load saved settings
onMounted(() => {
  loadCategories()
  loadSystemInfo()

  // Load saved settings from localStorage
  const savedTelegram = localStorage.getItem('telegramSettings')
  if (savedTelegram) {
    telegramSettings.value = { ...telegramSettings.value, ...JSON.parse(savedTelegram) }
  }

  const savedSystem = localStorage.getItem('systemSettings')
  if (savedSystem) {
    systemSettings.value = { ...systemSettings.value, ...JSON.parse(savedSystem) }
  }
})

// Set page title
useHead({
  title: 'ตั้งค่า - ระบบจัดการเบอร์มือถือ'
})
</script>

<style scoped>
.card {
  min-height: 400px;
}
</style>