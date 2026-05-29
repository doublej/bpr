<script lang="ts">
  import { base } from '$app/paths'
  import { obliterate } from 'orphan-obliterator'
  import { onMount } from 'svelte'
  import Terminal from '$lib/components/Terminal.svelte'

  type Mode = 'install' | 'run' | 'agent'
  let mode = $state<Mode>('install')
  let copied = $state(false)
  let step = $state(0)

  // One frame per step of a real agent workflow: orient → find → search → act → pipe.
  const steps = [
    { title: 'Orient in one shot', description: 'prime prints the whole contract — commands, id shapes, output rules — so an agent needs no second prompt.' },
    { title: 'Find the chat', description: 'Search returns short ids and positional @refs you can hand straight to the next command.' },
    { title: 'Search with filters', description: 'A compact query syntax mixes literal words with from:/has:/is:/after:/before:.' },
    { title: 'Act by id', description: 'send takes a short id and prints only the new message id — nothing to parse.' },
    { title: 'Pipe to JSON', description: 'Redirect anywhere and the output flips from a dense table to JSON automatically.' },
  ]

  const display_map: Record<Mode, string> = {
    install: 'go install github.com/doublej/bpr@latest',
    run: 'bpr chats list',
    agent: 'bpr prime',
  }
  const copy_map = display_map

  const features = [
    { icon: '#', title: 'Short stable ids', description: 'Every record gets a CHT-/MSG-/ACC-/USR- handle. Raw Matrix ids are accepted but never shown — they cannot structurally reach the agent.' },
    { icon: '⇄', title: 'JSON when piped', description: 'A dense table on a TTY, machine JSON the moment output is redirected. No --json flag to remember; the pipe is the signal.' },
    { icon: '⌕', title: 'Compact query syntax', description: 'from:me, has:media|image|file, is:group, after:7d — mixed freely with literal search words and ranked by relevance.' },
    { icon: '!', title: 'Structured errors', description: 'Failures carry a code, a message, and an actionable hint — and map to a stable exit code so scripts can branch.' },
    { icon: '◆', title: 'The prime contract', description: 'One command emits the full agent-orientation document in Markdown or JSON. Drop it into a system prompt and go.' },
    { icon: '◷', title: 'Watch, no daemon', description: 'Subscribe to a chat, then watch check returns only messages newer than your last check. Pull-style — bpr stays one-shot.' },
  ]

  onMount(() => {
    const instance = obliterate({
      selectors: ['p', '.tagline', '.description', '.feature-card p'],
      rules: { minLastLineWords: 3, maxProtectedChars: 40 },
    })
    return () => instance.destroy()
  })

  function copyCommand() {
    navigator.clipboard.writeText(copy_map[mode])
    copied = true
    setTimeout(() => (copied = false), 2000)
  }
</script>

<main>
  <section class="hero">
    <div class="container">
      <h1>The Beeper CLI built for agents</h1>
      <p class="tagline">bpr wraps Beeper Desktop in short stable ids, output that flips to JSON when piped, structured errors with hints, and a one-shot prime contract — everything an LLM needs to drive your chats.</p>

      <div class="hero-actions">
        <div class="mode-toggle">
          <button class:active={mode === 'install'} onclick={() => (mode = 'install')}>Install</button>
          <button class:active={mode === 'run'} onclick={() => (mode = 'run')}>Run</button>
          <button class:active={mode === 'agent'} onclick={() => (mode = 'agent')}>Agent</button>
        </div>
        <div class="command-box">
          <code>{display_map[mode]}</code>
          <button class="copy-btn" onclick={copyCommand}>{copied ? 'Copied' : 'Copy'}</button>
        </div>
      </div>

      <div class="hero-links">
        <a href="https://github.com/doublej/bpr" target="_blank" rel="noopener noreferrer" class="hero-link">View on GitHub</a>
      </div>
    </div>
  </section>

  <section class="demo">
    <div class="container">
      <div class="demo-header">
        <div class="demo-header-text">
          <h2>{steps[step].title}</h2>
          <p class="description">{steps[step].description}</p>
        </div>
        <div class="demo-nav">
          <button class="nav-arrow" disabled={step === 0} onclick={() => step--}>&larr;</button>
          <span class="demo-count">{step + 1} / {steps.length}</span>
          <button class="nav-arrow" disabled={step === steps.length - 1} onclick={() => step++}>&rarr;</button>
        </div>
      </div>
      <Terminal variant="green">
        {#if step === 0}
          <div><span class="tg-prompt">$</span> bpr prime</div>
          <div class="tg-bright">bpr — Beeper Desktop CLI for agents</div>
          <div><span class="tg-dim">token:</span> detected ✓  <span class="tg-dim">accounts:</span> 4 connected</div>
          <div><span class="tg-dim">ids:</span> CHT- MSG- ACC- USR-   <span class="tg-dim">refs:</span> @1..@N @last</div>
          <div><span class="tg-dim">output:</span> table on a TTY · JSON when piped</div>
        {:else if step === 1}
          <div><span class="tg-prompt">$</span> bpr chats search "design team"</div>
          <div><span class="tg-bright">@1</span>  CHT-7   Design Team       slack      12 unread</div>
          <div><span class="tg-bright">@2</span>  CHT-3   Jane Designer     whatsapp    2 unread</div>
          <div><span class="tg-bright">@3</span>  CHT-9   Figma Updates     slack       0 unread</div>
        {:else if step === 2}
          <div><span class="tg-prompt">$</span> bpr messages search "invoice has:file from:me after:2w"</div>
          <div><span class="tg-bright">@1</span>  MSG-4a  CHT-7  you  "Latest invoice attached →"  2d ago  📎</div>
          <div><span class="tg-bright">@2</span>  MSG-19  CHT-2  you  "Invoice #221 for March"     9d ago  📎</div>
          <div class="tg-dim">2 messages</div>
        {:else if step === 3}
          <div><span class="tg-prompt">$</span> bpr send CHT-7 "Approved — shipping today."</div>
          <div class="tg-bright">MSG-5c</div>
        {:else}
          <div><span class="tg-prompt">$</span> bpr chats list | jq '.[0]'</div>
          <div>{'{'}</div>
          <div>  <span class="tg-dim">"id":</span> "CHT-7",</div>
          <div>  <span class="tg-dim">"name":</span> "Design Team",</div>
          <div>  <span class="tg-dim">"network":</span> "slack",</div>
          <div>  <span class="tg-dim">"unread":</span> 12</div>
          <div>{'}'}</div>
        {/if}
      </Terminal>
    </div>
  </section>

  <section class="features">
    <div class="container">
      <h2>What it does</h2>
      <div class="grid">
        {#each features as feature}
          <div class="feature-card">
            <div class="feature-icon">{feature.icon}</div>
            <h3>{feature.title}</h3>
            <p>{feature.description}</p>
          </div>
        {/each}
      </div>
      <div class="features-cta">
        <a href="{base}/features" class="features-link">See all features &rarr;</a>
      </div>
    </div>
  </section>

  <section class="cta">
    <div class="container">
      <h2>Ready to start?</h2>
      <pre class="cta-install"><code>{display_map.install}</code></pre>
      <p>Needs <a href="https://www.beeper.com/" target="_blank" rel="noopener noreferrer">Beeper Desktop</a> running with <code class="inline">BEEPER_ACCESS_TOKEN</code> set · <a href="https://github.com/doublej/bpr" target="_blank" rel="noopener noreferrer">GitHub</a> · MIT License</p>
    </div>
  </section>
</main>

<style>
  .container {
    max-width: var(--container-max-width);
    margin: 0 auto;
    padding: 0 var(--container-padding);
  }

  section { padding: var(--section-padding) 0; }

  .hero { text-align: center; animation: fadeSlideUp 0.5s ease-out forwards; }
  h1 { font-size: 2.6rem; font-weight: 600; letter-spacing: -0.03em; margin-bottom: 1rem; }
  .tagline { font-size: 1.15rem; color: var(--text-secondary); max-width: 660px; margin: 0 auto 2rem; }

  .hero-actions { max-width: 540px; margin: 0 auto 1.5rem; }
  .mode-toggle { display: inline-flex; gap: 4px; background: var(--accent-subtle); padding: 4px; border-radius: 10px; margin-bottom: 12px; }
  .mode-toggle button {
    border: none; background: transparent; font: inherit; font-size: 0.85rem; font-weight: 500;
    color: var(--text-secondary); padding: 6px 16px; border-radius: 7px; cursor: pointer; transition: background 0.15s, color 0.15s;
  }
  .mode-toggle button.active { background: var(--bg-secondary); color: var(--text-primary); box-shadow: 0 1px 3px rgba(0,0,0,0.08); }

  .command-box {
    display: flex; align-items: center; justify-content: space-between; gap: 12px;
    background: var(--bg-code); border-radius: 10px; padding: 14px 16px;
  }
  .command-box code { color: var(--text-code); font-size: 0.9rem; }
  .copy-btn {
    border: none; background: rgba(255,255,255,0.1); color: #ddd; font: inherit; font-size: 0.8rem;
    padding: 6px 14px; border-radius: 6px; cursor: pointer; transition: background 0.15s;
  }
  .copy-btn:hover { background: rgba(255,255,255,0.18); }

  .hero-link { color: var(--accent); text-decoration: none; font-weight: 500; font-size: 0.95rem; }
  .hero-link:hover { text-decoration: underline; }

  .demo-header { display: flex; align-items: flex-end; justify-content: space-between; margin-bottom: 20px; gap: 16px; }
  .demo-header h2 { font-size: 1.4rem; font-weight: 600; }
  .demo-nav { display: flex; align-items: center; gap: 12px; flex-shrink: 0; }
  .nav-arrow {
    border: 1px solid var(--border); background: var(--bg-secondary); color: var(--text-primary);
    width: 36px; height: 36px; border-radius: 8px; cursor: pointer; font-size: 1rem;
  }
  .nav-arrow:disabled { opacity: 0.35; cursor: default; }
  .demo-count { font-family: 'DM Mono', monospace; font-size: 0.85rem; color: var(--text-tertiary); }

  .features h2, .cta h2 { font-size: 1.8rem; font-weight: 600; text-align: center; margin-bottom: 2rem; }
  .grid { display: grid; grid-template-columns: repeat(3, 1fr); gap: var(--grid-gap); }
  .feature-card { background: var(--bg-secondary); padding: 24px; border: 1px solid var(--border); border-radius: 12px; }
  .feature-icon { font-family: 'DM Mono', monospace; font-size: 1.4rem; color: var(--accent); margin-bottom: 12px; }
  .feature-card h3 { font-size: 1.05rem; font-weight: 600; margin-bottom: 8px; }
  .feature-card p { font-size: 0.95rem; color: var(--text-secondary); }
  .features-cta { text-align: center; margin-top: 2rem; }
  .features-link { color: var(--accent); text-decoration: none; font-weight: 500; }

  .cta { text-align: center; }
  .cta-install { display: inline-block; background: var(--bg-code); color: var(--text-code); padding: 14px 20px; border-radius: 10px; margin-bottom: 1rem; }
  .cta a { color: var(--accent); text-decoration: none; }
  .inline { background: var(--accent-subtle); padding: 2px 6px; border-radius: 4px; font-size: 0.85em; }

  @media (max-width: 1000px) { .grid { grid-template-columns: repeat(2, 1fr); } }
  @media (max-width: 700px) {
    .grid { grid-template-columns: 1fr; }
    h1 { font-size: 2rem; }
    .demo-header { flex-direction: column; align-items: flex-start; }
  }
</style>
