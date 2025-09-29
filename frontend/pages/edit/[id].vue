<template>
  <div class="px-4 sm:px-0">
    <div class="mb-6">
      <h1 class="text-2xl font-bold text-gray-900">แก้ไขข้อมูลเบอร์</h1>
    </div>

    <div v-if="loading" class="card">
      <div class="text-center py-8">
        <div class="animate-spin rounded-full h-8 w-8 border-b-2 border-blue-600 mx-auto"></div>
        <p class="mt-2 text-gray-600">กำลังโหลดข้อมูล...</p>
      </div>
    </div>

    <div v-else-if="!subscription" class="card">
      <div class="text-center py-8">
        <div class="text-red-500 text-6xl mb-4">❌</div>
        <h3 class="text-lg font-medium text-gray-900 mb-2">ไม่พบข้อมูลโปรโมชั่น</h3>
        <NuxtLink to="/" class="btn-primary">
          กลับหน้าหลัก
        </NuxtLink>
      </div>
    </div>

    <div v-else class="card">
      <form @submit.prevent="submitForm" class="space-y-6">
        <div class="grid grid-cols-1 md:grid-cols-2 gap-6">
          <div>
            <label class="block text-sm font-medium text-gray-700 mb-2">
              เบอร์มือถือ *
            </label>
            <input
              v-model="form.phone_number"
              type="tel"
              required
              class="form-input"
              placeholder="080-xxx-xxxx"
            />
          </div>

          <div>
            <label class="block text-sm font-medium text-gray-700 mb-2">
              หมวดหมู่ *
            </label>
            <input
              v-model="form.category"
              type="text"
              required
              class="form-input"
              placeholder="กรอกหมวดหมู่ เช่น เบอร์หลัก, เบอร์สำรอง"
              list="categories-list"
            />
            <datalist id="categories-list">
              <option v-for="category in categories" :key="category" :value="category">
                {{ category }}
              </option>
            </datalist>
            <p class="text-xs text-gray-500 mt-1">
              สามารถเลือกจากรายการหรือพิมพ์หมวดหมู่ใหม่ได้
            </p>
          </div>

          <div>
            <label class="block text-sm font-medium text-gray-700 mb-2">
              ค่ายมือถือ *
            </label>
            <select v-model="form.carrier" required class="form-select">
              <option value="">เลือกค่าย</option>
              <option v-for="carrier in carriers" :key="carrier" :value="carrier">
                {{ carrier }}
              </option>
            </select>
          </div>

          <div>
            <label class="block text-sm font-medium text-gray-700 mb-2">
              โปรโมชั่น *
            </label>
            <input
              v-model="form.promotion"
              type="text"
              required
              class="form-input"
              placeholder="ชื่อโปรโมชั่น"
            />
          </div>

          <div>
            <label class="block text-sm font-medium text-gray-700 mb-2">
              ราคา (บาท) *
            </label>
            <input
              v-model.number="form.price"
              type="number"
              step="0.01"
              min="0"
              required
              class="form-input"
              placeholder="0.00"
            />
          </div>

          <div>
            <label class="block text-sm font-medium text-gray-700 mb-2">
              วันที่สมัครโปร *
            </label>
            <input
              v-model="form.start_date"
              type="date"
              required
              class="form-input"
              @change="updateExpiryDate"
            />
          </div>

          <div>
            <label class="block text-sm font-medium text-gray-700 mb-2">
              วันที่โปรหมดอายุ (คำนวณอัตโนมัติ +30 วัน)
            </label>
            <input
              :value="calculatedExpiryDateFormatted"
              type="date"
              readonly
              class="form-input bg-gray-50 cursor-not-allowed"
              tabindex="-1"
            />
            <p class="text-xs text-blue-600 mt-1">
              <svg class="w-3 h-3 inline mr-1" fill="none" stroke="currentColor" viewBox="0 0 24 24">
                <path stroke-linecap="round" stroke-linejoin="round" stroke-width="2" d="M13 16h-1v-4h-1m1-4h.01M21 12a9 9 0 11-18 0 9 9 0 0118 0z"></path>
              </svg>
              คำนวณอัตโนมัติจากวันที่สมัครโปร
            </p>
          </div>

          <div>
            <label class="block text-sm font-medium text-gray-700 mb-2">
              วันที่ซิมหมดอายุ *
            </label>
            <input
              v-model="form.sim_expiry_date"
              type="date"
              required
              class="form-input"
            />
          </div>
        </div>

        <div class="bg-blue-50 p-4 rounded-lg">
          <h3 class="text-sm font-medium text-blue-900 mb-2">ข้อมูลที่คำนวณอัตโนมัติ</h3>
          <p class="text-sm text-blue-700">
            วันหมดอายุโปร: {{ calculatedExpiryDate }}
            <span class="text-xs text-blue-600">(วันสมัคร + 30 วัน)</span>
          </p>
        </div>

        <div class="flex justify-end space-x-4">
          <NuxtLink to="/" class="btn-secondary">
            ยกเลิก
          </NuxtLink>
          <button type="submit" :disabled="submitting" class="btn-primary disabled:opacity-50">
            {{ submitting ? 'กำลังบันทึก...' : 'บันทึกการแก้ไข' }}
          </button>
        </div>
      </form>
    </div>
  </div>
</template>

<script setup>
import { format, addDays } from 'date-fns'

const route = useRoute()
const { getSubscription, updateSubscription, getCategories, getCarriers } = useApi()

const subscription = ref(null)
const form = ref({
  phone_number: '',
  category: '',
  carrier: '',
  promotion: '',
  price: 0,
  start_date: '',
  sim_expiry_date: ''
})

const categories = ref([])
const carriers = ref([])
const loading = ref(true)
const submitting = ref(false)

const calculatedExpiryDate = computed(() => {
  if (!form.value.start_date) return 'กรุณาเลือกวันที่สมัครโปร'

  const startDate = new Date(form.value.start_date)
  const expiryDate = addDays(startDate, 30)
  return format(expiryDate, 'dd/MM/yyyy')
})

const calculatedExpiryDateFormatted = computed(() => {
  if (!form.value.start_date) return ''

  const startDate = new Date(form.value.start_date)
  const expiryDate = addDays(startDate, 30)
  return format(expiryDate, 'yyyy-MM-dd')
})

const updateExpiryDate = () => {
  // This function is called when start_date changes
  // The computed property will automatically update the display
}

const loadSubscription = async () => {
  try {
    const id = route.params.id
    subscription.value = await getSubscription(id)

    // Populate form
    form.value = {
      phone_number: subscription.value.phone_number,
      category: subscription.value.category,
      carrier: subscription.value.carrier,
      promotion: subscription.value.promotion,
      price: subscription.value.price,
      start_date: subscription.value.start_date.split('T')[0],
      sim_expiry_date: subscription.value.sim_expiry_date.split('T')[0]
    }
  } catch (error) {
    console.error('Error loading subscription:', error)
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

const submitForm = async () => {
  submitting.value = true
  try {
    const updateData = {
      ...form.value,
      start_date: new Date(form.value.start_date).toISOString(),
      sim_expiry_date: new Date(form.value.sim_expiry_date).toISOString()
    }

    await updateSubscription(route.params.id, updateData)

    await navigateTo('/')
  } catch (error) {
    console.error('Error updating subscription:', error)
    alert('เกิดข้อผิดพลาดในการบันทึกข้อมูล')
  } finally {
    submitting.value = false
  }
}

onMounted(() => {
  loadSubscription()
  loadCategories()
  loadCarriers()
})
</script>