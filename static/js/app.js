import { createApp, ref, onMounted, watch } from 'https://unpkg.com/vue@3/dist/vue.esm-browser.js'

const MONTHS_FUTURE = 12

async function fetchBudgetItems(type, startDate, endDate) {
  const url = `/api/v1/budget-items?type=${type}&start=${startDate}&end=${endDate}`
  const response = await fetch(url)
  const json = await response.json()
  return json.data
}

function getStartEndDates() {
  let rangeStart = new Date()
  rangeStart.setDate(1) // Start on the first day of the current month
  let rangeEnd = new Date()
  rangeEnd.setMonth(rangeEnd.getMonth() + MONTHS_FUTURE + 1) // Set to 1 after the month we want
  rangeEnd.setDate(0)                                   // Then we set the day to 0 to get the last day of the previous month


  const startDate = rangeStart.toISOString().slice(0, 10)
  const endDate = rangeEnd.toISOString().slice(0, 10)

  return [startDate, endDate]
}

createApp({
  setup() {
    const incomes = ref([])
    const expenses = ref([])
    const reservations = ref([])
    const permanentReservations = ref([])

    async function fetchAllBudgetItems() {
      const [startDate, endDate] = getStartEndDates()

      const [i, e, r, p] = await Promise.all([
        fetchBudgetItems('Income', startDate, endDate),
        fetchBudgetItems('Expense', startDate, endDate),
        fetchBudgetItems('Reservation', startDate, endDate),
        fetchBudgetItems('PermanentReservation', startDate, endDate),
      ])

      incomes.value = i
      expenses.value = e
      reservations.value = r
      permanentReservations.value = p
    }

    onMounted(fetchAllBudgetItems)


    const defaultForm = () => ({
      type: '',
      description: '',
      amount: 0.00,
      start: '',
      end: '',
    })

    const form = ref(defaultForm())
    const showForm = ref(false)

    watch(showForm, (newVal) => {
      if (!newVal) {
        form.value = defaultForm()
      }
    })

    async function createBudgetItem() {
      const submission = {
        type: form.value.type,
        description: form.value.description,
        amount_cents: Math.round(form.value.amount * 100),
        ...(form.value.start && { start: form.value.start }),
        ...(form.value.end && { end: form.value.end })
      }

      await fetch('/api/v1/budget-items', {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify(submission)
      })
      showForm.value = false
      fetchAllBudgetItems()
    }

    async function deleteBudgetItem(id) {
      await fetch(`/api/v1/budget-items/${id}`, {
          method: 'DELETE',
      })
      fetchAllBudgetItems()
    }

    return { incomes, expenses, reservations, permanentReservations, showForm, form, createBudgetItem, deleteBudgetItem }
  }
}).mount('#app')
