# Ollama Integration Guide

## Setup

Make sure Ollama is running on your VM:

```bash
# Start Ollama (or ensure it's already running)
ollama serve
```

Pull the model if you haven't already:

```bash
ollama pull llama3.2:3b
```

Test it works:

```bash
ollama run llama3.2:3b "explain simply the simplex method"
```

## Configuration

Update your `.env` file:

```env
USE_OLLAMA=true
OLLAMA_URL=http://localhost:11434
OLLAMA_MODEL=llama3.2:3b
```

## What It Does

With Ollama enabled, your app now:

1. **GitHub Stars Notifications** - Adds AI-generated insights like:
   - "Your repository is gaining excellent momentum! 🚀" 
   - Calculates growth percentage and generates contextual messages

2. **API Stats Notifications** - Adds AI analysis of:
   - Request patterns and significance
   - Growth trends in unique IPs and repositories
   - Smart observations about activity spikes

3. **Smart Formatting** - All insights are kept concise (15-20 words max) and natural-sounding

## Performance Notes

- Ollama calls have a 30-second timeout per request
- If Ollama is unavailable, the app still works (it just skips AI insights and logs a warning)
- Running llama3.2:3b is lightweight and suitable for a VM with modest resources

## Alternative Models

You can use other Ollama models:

```env
OLLAMA_MODEL=llama2:7b
OLLAMA_MODEL=mistral:latest
OLLAMA_MODEL=neural-chat:latest
```

Just make sure to pull them first:

```bash
ollama pull mistral:latest
```

## Disable Ollama

Simply set:

```env
USE_OLLAMA=false
```

The app will work normally without AI insights.
