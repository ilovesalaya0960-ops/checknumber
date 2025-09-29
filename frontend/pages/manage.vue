<template>
  <div class="px-4 sm:px-0">
    <!-- Header -->
    <div class="flex justify-between items-center mb-6">
      <div>
        <h1 class="text-2xl font-bold text-gray-900">จัดการเบอร์มือถือ</h1>
        <p class="mt-1 text-gray-600">เพิ่ม แก้ไข และจัดการข้อมูลเบอร์มือถือทั้งหมด</p>
      </div>
      <NuxtLink to="/add" class="btn-primary">
        <svg class="w-4 h-4 mr-2" fill="none" stroke="currentColor" viewBox="0 0 24 24">
          <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 4v16m8-8H4"></path>
        </svg>
        เพิ่มเบอร์ใหม่
      </NuxtLink>
    </div>

    <!-- Quick Stats -->
    <div class="grid grid-cols-1 md:grid-cols-4 gap-4 mb-6">
      <div class="bg-blue-50 p-4 rounded-lg">
        <div class="flex items-center">
          <div class="p-2 bg-blue-100 rounded-lg">
            <svg class="w-5 h-5 text-blue-600" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 18h.01M8 21h8a2 2 0 002-2V5a2 2 0 00-2-2H8a2 2 0 00-2 2v14a2 2 0 002 2z"></path>
            </svg>
          </div>
          <div class="ml-3">
            <p class="text-sm text-blue-600">เบอร์ทั้งหมด</p>
            <p class="text-xl font-bold text-blue-900">{{ totalSubscriptions }}</p>
          </div>
        </div>
      </div>

      <div class="bg-green-50 p-4 rounded-lg">
        <div class="flex items-center">
          <div class="p-2 bg-green-100 rounded-lg">
            <svg class="w-5 h-5 text-green-600" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M9 12l2 2 4-4m6 2a9 9 0 11-18 0 9 9 0 0118 0z"></path>
            </svg>
          </div>
          <div class="ml-3">
            <p class="text-sm text-green-600">ใช้งานปกติ</p>
            <p class="text-xl font-bold text-green-900">{{ activeSubscriptions }}</p>
          </div>
        </div>
      </div>

      <div class="bg-yellow-50 p-4 rounded-lg">
        <div class="flex items-center">
          <div class="p-2 bg-yellow-100 rounded-lg">
            <svg class="w-5 h-5 text-yellow-600" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 9v2m0 4h.01m-6.938 4h13.856c1.54 0 2.502-1.667 1.732-2.5L13.732 4c-.77-.833-1.964-.833-2.732 0L5.081 16.5c-.77.833.192 2.5 1.732 2.5z"></path>
            </svg>
          </div>
          <div class="ml-3">
            <p class="text-sm text-yellow-600">ใกล้หมดอายุ</p>
            <p class="text-xl font-bold text-yellow-900">{{ expiringSubscriptions }}</p>
          </div>
        </div>
      </div>

      <div class="bg-purple-50 p-4 rounded-lg">
        <div class="flex items-center">
          <div class="p-2 bg-purple-100 rounded-lg">
            <svg class="w-5 h-5 text-purple-600" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 8c-1.657 0-3 .895-3 2s1.343 2 3 2 3 .895 3 2-1.343 2-3 2m0-8c1.11 0 2.08.402 2.599 1M12 8V7m0 1v8m0 0v1m0-1c-1.11 0-2.08-.402-2.599-1"></path>
            </svg>
          </div>
          <div class="ml-3">
            <p class="text-sm text-purple-600">ค่าใช้จ่ายรวม</p>
            <p class="text-xl font-bold text-purple-900">{{ formatCurrency(totalCost) }}</p>
          </div>
        </div>
      </div>
    </div>

    <!-- Search and Filters -->
    <div class="card mb-6">
      <div class="grid grid-cols-1 md:grid-cols-4 gap-4">
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-2">ค้นหา</label>
          <input
            v-model="searchQuery"
            type="text"
            placeholder="ค้นหาเบอร์หรือโปรโมชั่น..."
            class="form-input"
          />
        </div>
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-2">หมวดหมู่</label>
          <select v-model="filters.category" @change="loadSubscriptions" class="form-select">
            <option value="">ทั้งหมด</option>
            <option v-for="category in categories" :key="category" :value="category">
              {{ category }}
            </option>
          </select>
        </div>
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-2">ค่ายมือถือ</label>
          <select v-model="filters.carrier" @change="loadSubscriptions" class="form-select">
            <option value="">ทั้งหมด</option>
            <option v-for="carrier in carriers" :key="carrier" :value="carrier">
              {{ carrier }}
            </option>
          </select>
        </div>
        <div>
          <label class="block text-sm font-medium text-gray-700 mb-2">สถานะ</label>
          <select v-model="filters.status" @change="applyFilters" class="form-select">
            <option value="">ทั้งหมด</option>
            <option value="active">ใช้งานปกติ</option>
            <option value="expiring">ใกล้หมดอายุ</option>
            <option value="expired">หมดอายุแล้ว</option>
          </select>
        </div>
      </div>
      <div class="mt-4 flex justify-between items-center">
        <button @click="clearFilters" class="btn-secondary">
          ล้างตัวกรอง
        </button>
        <div class="flex space-x-2">
          <button @click="exportSelectedPhones" :disabled="selectedItems.length === 0"
                  class="inline-flex items-center px-4 py-2 bg-green-600 border border-transparent rounded-md font-semibold text-xs text-white uppercase tracking-widest hover:bg-green-700 focus:bg-green-700 active:bg-green-900 focus:outline-none focus:ring-2 focus:ring-green-500 focus:ring-offset-2 transition ease-in-out duration-150 disabled:opacity-50">
            <svg class="w-4 h-4 mr-2" fill="none" stroke="currentColor" viewBox="0 0 24 24">
              <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M12 10v6m0 0l-3-3m3 3l3-3m2 8H7a2 2 0 01-2-2V5a2 2 0 012-2h5.586a1 1 0 01.707.293l5.414 5.414a1 1 0 01.293.707V19a2 2 0 01-2 2z"></path>
            </svg>
            Export รายงาน ({{ selectedItems.length }})
          </button>
          <button @click="bulkAction('renew')" :disabled="selectedItems.length === 0"
                  class="btn-primary disabled:opacity-50">
            ต่ออายุรายการที่เลือก
          </button>
          <button @click="bulkAction('delete')" :disabled="selectedItems.length === 0"
                  class="btn-danger disabled:opacity-50">
            ลบรายการที่เลือก
          </button>
        </div>
      </div>
    </div>

    <!-- Subscriptions Table -->
    <div class="card">
      <div class="flex justify-between items-center mb-4">
        <h3 class="text-lg font-semibold text-gray-900">
          รายการเบอร์มือถือ ({{ filteredSubscriptions.length }} รายการ)
        </h3>
        <div class="flex items-center space-x-2">
          <label class="flex items-center">
            <input
              type="checkbox"
              :checked="selectedItems.length === filteredSubscriptions.length && filteredSubscriptions.length > 0"
              @change="toggleSelectAll"
              class="rounded border-gray-300 text-blue-600 focus:ring-blue-500"
            />
            <span class="ml-2 text-sm text-gray-700">เลือกทั้งหมด</span>
          </label>
        </div>
      </div>

      <div v-if="loading" class="text-center py-8">
        <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-blue-600 mx-auto"></div>
        <p class="mt-2 text-gray-600">กำลังโหลด...</p>
      </div>

      <div v-else-if="filteredSubscriptions.length === 0" class="text-center py-8">
        <div class="text-gray-400 text-6xl mb-4">📱</div>
        <p class="text-gray-500 text-lg">ไม่พบข้อมูลเบอร์มือถือ</p>
        <NuxtLink to="/add" class="btn-primary mt-4 inline-block">
          เพิ่มเบอร์แรก
        </NuxtLink>
      </div>

      <div v-else class="overflow-x-auto">
        <table class="min-w-full divide-y divide-gray-200">
          <thead class="bg-gray-50">
            <tr>
              <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                <input
                  type="checkbox"
                  :checked="selectedItems.length === filteredSubscriptions.length && filteredSubscriptions.length > 0"
                  @change="toggleSelectAll"
                  class="rounded border-gray-300 text-blue-600 focus:ring-blue-500"
                />
              </th>
              <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                เบอร์มือถือ
              </th>
              <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                หมวดหมู่
              </th>
              <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                ค่าย
              </th>
              <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                โปรโมชั่น
              </th>
              <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                ราคา
              </th>
              <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                วันหมดอายุ
              </th>
              <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                สถานะ
              </th>
              <th class="px-6 py-3 text-left text-xs font-medium text-gray-500 uppercase tracking-wider">
                จัดการ
              </th>
            </tr>
          </thead>
          <tbody class="bg-white divide-y divide-gray-200">
            <tr v-for="subscription in paginatedSubscriptions" :key="subscription.id"
                :class="selectedItems.includes(subscription.id) ? 'bg-blue-50' : 'hover:bg-gray-50'">
              <td class="px-6 py-4 whitespace-nowrap">
                <input
                  type="checkbox"
                  :value="subscription.id"
                  v-model="selectedItems"
                  class="rounded border-gray-300 text-blue-600 focus:ring-blue-500"
                />
              </td>
              <td class="px-6 py-4 whitespace-nowrap">
                <div class="text-sm font-medium text-gray-900">{{ subscription.phone_number }}</div>
                <div class="text-sm text-gray-500">{{ subscription.category }}</div>
              </td>
              <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-500">
                <span class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium"
                      :class="getCategoryColor(subscription.category)">
                  {{ subscription.category }}
                </span>
              </td>
              <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-500">
                {{ subscription.carrier }}
              </td>
              <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-500">
                {{ subscription.promotion }}
              </td>
              <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-500">
                {{ formatCurrency(subscription.price) }}
              </td>
              <td class="px-6 py-4 whitespace-nowrap text-sm text-gray-500">
                {{ formatDate(subscription.expiry_date) }}
              </td>
              <td class="px-6 py-4 whitespace-nowrap">
                <span :class="getStatusClass(subscription.expiry_date)"
                      class="inline-flex items-center px-2.5 py-0.5 rounded-full text-xs font-medium">
                  {{ getStatus(subscription.expiry_date) }}
                </span>
              </td>
              <td class="px-6 py-4 whitespace-nowrap text-sm font-medium space-x-2">
                <NuxtLink
                  :to="`/edit/${subscription.id}`"
                  class="text-blue-600 hover:text-blue-900"
                >
                  แก้ไข
                </NuxtLink>
                <button
                  @click="deleteSubscription(subscription.id)"
                  class="text-red-600 hover:text-red-900"
                >
                  ลบ
                </button>
              </td>
            </tr>
          </tbody>
        </table>
      </div>

      <!-- Pagination -->
      <div v-if="totalPages > 1" class="mt-6 flex justify-between items-center">
        <div class="text-sm text-gray-700">
          แสดง {{ (currentPage - 1) * itemsPerPage + 1 }} ถึง
          {{ Math.min(currentPage * itemsPerPage, filteredSubscriptions.length) }}
          จาก {{ filteredSubscriptions.length }} รายการ
        </div>
        <div class="flex space-x-2">
          <button
            @click="currentPage--"
            :disabled="currentPage <= 1"
            class="btn-secondary disabled:opacity-50 disabled:cursor-not-allowed"
          >
            ก่อนหน้า
          </button>
          <span class="px-3 py-2 text-sm text-gray-700">
            หน้า {{ currentPage }} จาก {{ totalPages }}
          </span>
          <button
            @click="currentPage++"
            :disabled="currentPage >= totalPages"
            class="btn-secondary disabled:opacity-50 disabled:cursor-not-allowed"
          >
            ถัดไป
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { format, differenceInDays } from 'date-fns'
import th from 'date-fns/locale/th/index.js'

const { getSubscriptions, deleteSubscription: apiDeleteSubscription, getCategories, getCarriers } = useApi()

const subscriptions = ref([])
const categories = ref([])
const carriers = ref([])
const loading = ref(false)
const searchQuery = ref('')
const selectedItems = ref([])

const filters = ref({
  category: '',
  carrier: '',
  status: ''
})

const currentPage = ref(1)
const itemsPerPage = ref(20)

const totalSubscriptions = computed(() => subscriptions.value.length)
const activeSubscriptions = computed(() => {
  return subscriptions.value.filter(sub => {
    const expiry = new Date(sub.expiry_date)
    return differenceInDays(expiry, new Date()) > 5
  }).length
})
const expiringSubscriptions = computed(() => {
  return subscriptions.value.filter(sub => {
    const expiry = new Date(sub.expiry_date)
    const days = differenceInDays(expiry, new Date())
    return days >= 0 && days <= 5
  }).length
})
const totalCost = computed(() => {
  return subscriptions.value.reduce((sum, sub) => sum + sub.price, 0)
})

const filteredSubscriptions = computed(() => {
  let filtered = subscriptions.value

  // Search filter
  if (searchQuery.value) {
    const query = searchQuery.value.toLowerCase()
    filtered = filtered.filter(sub =>
      sub.phone_number.toLowerCase().includes(query) ||
      sub.promotion.toLowerCase().includes(query)
    )
  }

  // Category filter
  if (filters.value.category) {
    filtered = filtered.filter(sub => sub.category === filters.value.category)
  }

  // Carrier filter
  if (filters.value.carrier) {
    filtered = filtered.filter(sub => sub.carrier === filters.value.carrier)
  }

  // Status filter
  if (filters.value.status) {
    const now = new Date()
    filtered = filtered.filter(sub => {
      const expiry = new Date(sub.expiry_date)
      const days = differenceInDays(expiry, now)

      switch (filters.value.status) {
        case 'active':
          return days > 5
        case 'expiring':
          return days >= 0 && days <= 5
        case 'expired':
          return days < 0
        default:
          return true
      }
    })
  }

  return filtered
})

const totalPages = computed(() => {
  return Math.ceil(filteredSubscriptions.value.length / itemsPerPage.value)
})

const paginatedSubscriptions = computed(() => {
  const start = (currentPage.value - 1) * itemsPerPage.value
  const end = start + itemsPerPage.value
  return filteredSubscriptions.value.slice(start, end)
})

const loadSubscriptions = async () => {
  loading.value = true
  try {
    const response = await getSubscriptions({ limit: 1000 })
    subscriptions.value = response.data
  } catch (error) {
    console.error('Error loading subscriptions:', error)
  } finally {
    loading.value = false
  }
}

const loadCategories = async () => {
  try {
    categories.value = await getCategories()
  } catch (error) {
    console.error('Error loading categories:', error)
  }
}

const loadCarriers = async () => {
  try {
    carriers.value = await getCarriers()
  } catch (error) {
    console.error('Error loading carriers:', error)
  }
}

const clearFilters = () => {
  searchQuery.value = ''
  filters.value = {
    category: '',
    carrier: '',
    status: ''
  }
  currentPage.value = 1
}

const applyFilters = () => {
  currentPage.value = 1
}

const toggleSelectAll = () => {
  if (selectedItems.value.length === filteredSubscriptions.value.length) {
    selectedItems.value = []
  } else {
    selectedItems.value = filteredSubscriptions.value.map(sub => sub.id)
  }
}

const bulkAction = async (action) => {
  if (selectedItems.value.length === 0) return

  if (action === 'delete') {
    if (!confirm(`คุณแน่ใจหรือไม่ที่จะลบ ${selectedItems.value.length} รายการ?`)) {
      return
    }

    try {
      for (const id of selectedItems.value) {
        await apiDeleteSubscription(id)
      }
      selectedItems.value = []
      await loadSubscriptions()
    } catch (error) {
      console.error('Error deleting subscriptions:', error)
      alert('เกิดข้อผิดพลาดในการลบข้อมูล')
    }
  }
}

const exportSelectedPhones = () => {
  if (selectedItems.value.length === 0) return

  // Get selected subscriptions data
  const selectedSubscriptions = subscriptions.value.filter(sub =>
    selectedItems.value.includes(sub.id)
  )

  // Prepare CSV data with required fields
  const csvData = selectedSubscriptions.map(sub => ({
    'เบอร์มือถือ': sub.phone_number,
    'ค่ายมือถือ': sub.carrier,
    'โปรโมชั่นที่สมัคร': sub.promotion,
    'วันหมดอายุโปร': formatDate(sub.expiry_date),
    'วันหมดอายุซิม': formatDate(sub.sim_expiry_date),
    'หมวดหมู่': sub.category,
    'ราคา': sub.price,
    'วันที่สมัคร': formatDate(sub.start_date)
  }))

  // Convert to CSV format
  const headers = Object.keys(csvData[0])
  const csvContent = [
    headers.join(','),
    ...csvData.map(row => headers.map(header => {
      const value = row[header]
      // Escape commas and quotes in CSV
      if (typeof value === 'string' && (value.includes(',') || value.includes('"'))) {
        return `"${value.replace(/"/g, '""')}"`
      }
      return value
    }).join(','))
  ].join('\n')

  // Add BOM for proper UTF-8 encoding in Excel
  const BOM = '\uFEFF'
  const blob = new Blob([BOM + csvContent], { type: 'text/csv;charset=utf-8' })

  // Create download link
  const url = window.URL.createObjectURL(blob)
  const link = document.createElement('a')
  link.href = url

  // Generate filename with timestamp
  const timestamp = new Date().toISOString().slice(0, 19).replace(/[:\-T]/g, '')
  link.download = `รายงานเบอร์มือถือที่เลือก_${timestamp}.csv`

  // Trigger download
  document.body.appendChild(link)
  link.click()
  document.body.removeChild(link)
  window.URL.revokeObjectURL(url)

  // Show success message
  alert(`Export รายงานเรียบร้อย! ดาวน์โหลด ${selectedItems.value.length} รายการ`)
}

const deleteSubscription = async (id) => {
  if (confirm('คุณแน่ใจหรือไม่ที่จะลบโปรโมชั่นนี้?')) {
    try {
      await apiDeleteSubscription(id)
      await loadSubscriptions()
    } catch (error) {
      console.error('Error deleting subscription:', error)
      alert('เกิดข้อผิดพลาดในการลบข้อมูล')
    }
  }
}

const formatCurrency = (amount) => {
  return new Intl.NumberFormat('th-TH', {
    style: 'currency',
    currency: 'THB'
  }).format(amount)
}

const formatDate = (dateString) => {
  return format(new Date(dateString), 'dd/MM/yyyy', { locale: th })
}

const getStatus = (expiryDate) => {
  const now = new Date()
  const expiry = new Date(expiryDate)
  const daysLeft = differenceInDays(expiry, now)

  if (daysLeft < 0) return 'หมดอายุแล้ว'
  if (daysLeft <= 5) return 'ใกล้หมดอายุ'
  return 'ปกติ'
}

const getStatusClass = (expiryDate) => {
  const now = new Date()
  const expiry = new Date(expiryDate)
  const daysLeft = differenceInDays(expiry, now)

  if (daysLeft < 0) return 'bg-red-100 text-red-800'
  if (daysLeft <= 5) return 'bg-yellow-100 text-yellow-800'
  return 'bg-green-100 text-green-800'
}

const getCategoryColor = (category) => {
  const colors = {
    'เบอร์หลัก': 'bg-blue-100 text-blue-800',
    'เบอร์สำรอง': 'bg-green-100 text-green-800',
    'เบอร์ลูกค้า': 'bg-purple-100 text-purple-800',
    'เบอร์ใช้งานแคมเปญ': 'bg-yellow-100 text-yellow-800',
    'เบอร์ขาย': 'bg-pink-100 text-pink-800',
    'เบอร์โปรเสริม': 'bg-indigo-100 text-indigo-800',
    'เบอร์ IoT': 'bg-gray-100 text-gray-800',
    'เบอร์แอดมิน': 'bg-red-100 text-red-800',
    'เบอร์ซัพพอร์ต': 'bg-orange-100 text-orange-800',
    'เบอร์ทดลอง': 'bg-cyan-100 text-cyan-800'
  }
  return colors[category] || 'bg-gray-100 text-gray-800'
}

// Watch for search query changes
watch(searchQuery, () => {
  currentPage.value = 1
})

onMounted(() => {
  loadSubscriptions()
  loadCategories()
  loadCarriers()
})

// Set page title
useHead({
  title: 'จัดการเบอร์ - ระบบจัดการเบอร์มือถือ'
})
</script>