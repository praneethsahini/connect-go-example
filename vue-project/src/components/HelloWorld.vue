<script setup>
import { ref } from 'vue'

defineProps({
  msg: {
    type: String,
    required: true,
  },
})

const name = ref('')
const num1 = ref(null)
const num2 = ref(null)
const greeting = ref('')
const loading = ref(false)
const error = ref('')

// Use relative URLs - nginx will proxy to backend service in Kubernetes
// For local dev with Vite proxy, use relative URLs (vite.config.js handles proxy)
// For Kubernetes, nginx.conf proxies API requests to backend service
const API_BASE_URL = import.meta.env.VITE_API_URL || ''

// Computed property for button disabled state
const isFormValid = () => {
  return name.value.trim() && 
         num1.value !== null && 
         num1.value !== '' && 
         !isNaN(num1.value) &&
         num2.value !== null && 
         num2.value !== '' && 
         !isNaN(num2.value)
}

const callGreetEndpoint = async () => {
  if (!name.value.trim()) {
    error.value = 'Please enter a name'
    return
  }

  if (num1.value === null || num1.value === '') {
    error.value = 'Please enter num1'
    return
  }

  if (num2.value === null || num2.value === '') {
    error.value = 'Please enter num2'
    return
  }

  loading.value = true
  error.value = ''
  greeting.value = ''

  try {
    // Use relative URLs - nginx proxies to backend in Kubernetes, Vite proxies in local dev
    const response = await fetch(`${API_BASE_URL}/greet.v1.GreetService/Greet`, {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
      },
      body: JSON.stringify({
        name: name.value.trim()
      })
    })

    if (!response.ok) {
      const errorText = await response.text()
      throw new Error(`HTTP error! status: ${response.status}, message: ${errorText}`)
    }

    const addNumbersResponse = await fetch(`${API_BASE_URL}/addnumbers.v1.AddNumbersService/AddNumbers`, {
      method: 'POST',
      headers: {
        'Content-Type': 'application/json',
      },
      body: JSON.stringify({
        num1: typeof num1.value === 'number' ? num1.value : parseFloat(num1.value),
        num2: typeof num2.value === 'number' ? num2.value : parseFloat(num2.value)
      })
    })

    if (!addNumbersResponse.ok) {
      const errorText = await addNumbersResponse.text()
      throw new Error(`HTTP error on AddNumbers! status: ${addNumbersResponse.status}, message: ${errorText}`)
    }

    const data = await response.json()
    const addNumbersData = await addNumbersResponse.json()
    greeting.value = (data.greeting || '') + ' -> ' + (addNumbersData.resp || 'No response')
  } catch (err) {
    error.value = err.message || 'Failed to call the endpoint'
    console.error('Error calling endpoint:', err)
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <div class="greetings">
    <h1 class="green">{{ msg }}</h1>
    <h3>
      You've successfully created a project with
      <a href="https://vite.dev/" target="_blank" rel="noopener">Vite</a> +
      <a href="https://vuejs.org/" target="_blank" rel="noopener">Vue 3</a>.
    </h3>

    <div class="greet-form">
      <h2>Greet Service</h2>
      <div class="form-group">
        <label for="name-input">Name:</label>
        <input
          id="name-input"
          key="name-input"
          v-model="name"
          type="text"
          placeholder="Enter your name (e.g., Jane)"
          :disabled="loading"
          @keyup.enter="callGreetEndpoint"
        />
      </div>
      <div class="form-group">
        <label for="num1-input">Number 1:</label>
        <input
          id="num1-input"
          key="num1-input"
          v-model.number="num1"
          type="number"
          step="any"
          placeholder="Enter first number"
          :disabled="loading"
          @keyup.enter="callGreetEndpoint"
        />
      </div>
      <div class="form-group">
        <label for="num2-input">Number 2:</label>
        <input
          id="num2-input"
          key="num2-input"
          v-model.number="num2"
          type="number"
          step="any"
          placeholder="Enter second number"
          :disabled="loading"
          @keyup.enter="callGreetEndpoint"
        />
      </div>
      <button 
        @click="callGreetEndpoint" 
        :disabled="loading || !isFormValid()"
        class="greet-button"
      >
        {{ loading ? 'Calling...' : 'Greet' }}
      </button>

      <div v-if="error" class="error-message">
        Error: {{ error }}
      </div>

      <div v-if="greeting" class="greeting-response">
        <strong>Response:</strong> {{ greeting }}
      </div>
    </div>
  </div>
</template>

<style scoped>
h1 {
  font-weight: 500;
  font-size: 2.6rem;
  position: relative;
  top: -10px;
}

h3 {
  font-size: 1.2rem;
}

.greetings h1,
.greetings h3 {
  text-align: center;
}

.greet-form {
  margin-top: 2rem;
  padding: 1.5rem;
  border: 1px solid #e0e0e0;
  border-radius: 8px;
  background-color: #f9f9f9;
  max-width: 500px;
  margin-left: auto;
  margin-right: auto;
}

.greet-form h2 {
  margin-top: 0;
  margin-bottom: 1rem;
  color: #42b983;
}

.form-group {
  margin-bottom: 1rem;
}

.form-group label {
  display: block;
  margin-bottom: 0.5rem;
  font-weight: 500;
  color: #2c3e50;
}

.form-group input {
  width: 100%;
  padding: 0.75rem;
  border: 1px solid #ddd;
  border-radius: 4px;
  font-size: 1rem;
  box-sizing: border-box;
}

.form-group input:focus {
  outline: none;
  border-color: #42b983;
  box-shadow: 0 0 0 2px rgba(66, 185, 131, 0.2);
}

.form-group input:disabled {
  background-color: #f5f5f5;
  cursor: not-allowed;
}

.greet-button {
  padding: 0.75rem 1.5rem;
  background-color: #42b983;
  color: white;
  border: none;
  border-radius: 4px;
  font-size: 1rem;
  font-weight: 500;
  cursor: pointer;
  transition: background-color 0.3s;
}

.greet-button:hover:not(:disabled) {
  background-color: #35a372;
}

.greet-button:disabled {
  background-color: #ccc;
  cursor: not-allowed;
}

.error-message {
  margin-top: 1rem;
  padding: 0.75rem;
  background-color: #fee;
  border: 1px solid #fcc;
  border-radius: 4px;
  color: #c33;
}

.greeting-response {
  margin-top: 1rem;
  padding: 0.75rem;
  background-color: #e8f5e9;
  border: 1px solid #c8e6c9;
  border-radius: 4px;
  color: #2e7d32;
}

.greeting-response strong {
  display: block;
  margin-bottom: 0.25rem;
}

@media (min-width: 1024px) {
  .greetings h1,
  .greetings h3 {
    text-align: left;
  }
}
</style>
