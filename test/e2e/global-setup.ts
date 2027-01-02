const timeoutMs = 60_000

export default async function globalSetup() {
  const baseURL = process.env.BASE_URL ?? "http://frontend:3000"
  const deadline = Date.now() + timeoutMs

  while (Date.now() < deadline) {
    try {
      const response = await fetch(`${baseURL}/api/v1/todos`)
      if (response.status === 200) {
        return
      }
    } catch {}
    await new Promise((resolve) => setTimeout(resolve, 1000))
  }

  throw new Error(`${baseURL}/api/v1/todos did not answer 200 within 60 s`)
}
