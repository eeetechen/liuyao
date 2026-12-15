export async function copyTextRobust(text: string): Promise<boolean> {
  try {
    if (navigator.clipboard && window.isSecureContext) {
      await navigator.clipboard.writeText(text)
      return true
    }
  } catch {
    // Fallback below for HTTP LAN environments
  }
  try {
    const textarea = document.createElement('textarea')
    textarea.value = text
    textarea.style.position = 'fixed'
    textarea.style.top = '-9999px'
    textarea.style.left = '-9999px'
    textarea.setAttribute('readonly', '')
    document.body.appendChild(textarea)
    textarea.select()
    const ok = document.execCommand('copy')
    document.body.removeChild(textarea)
    return ok
  } catch {
    return false
  }
}

export async function copyAndOpenDeepSeek(prompt: string): Promise<{ copied: boolean }> {
  const copied = await copyTextRobust(prompt)
  window.open('https://chat.deepseek.com', '_blank', 'noopener,noreferrer')
  return { copied }
}
