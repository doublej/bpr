<script lang="ts">
  import { onMount } from 'svelte'
  import { obliterate } from 'orphan-obliterator'
  import Terminal from '$lib/components/Terminal.svelte'

  onMount(() => {
    const instance = obliterate({
      selectors: ['.feature p', '.subtitle'],
      rules: { minLastLineWords: 3, maxProtectedChars: 40 },
    })
    return () => instance.destroy()
  })
</script>

<main>
  <section class="hero">
    <div class="container">
      <h1>What makes bpr different</h1>
      <p class="subtitle">A thin adapter over the official Beeper SDK, shaped end to end around how an LLM agent actually reads, decides, and acts.</p>
    </div>
  </section>

  <section class="feature">
    <div class="container">
      <h2># Short stable ids — raw Matrix ids never escape</h2>
      <p>Every chat, message, account, and contact is shown as a short prefixed handle (CHT-, MSG-, ACC-, USR-). The opaque Beeper/Matrix id is accepted as input and stored behind the handle, but it is never displayed — so a multi-line room id can't blow up an agent's context, and the same handle round-trips into the next command unchanged.</p>
      <Terminal variant="green">
        <div><span class="tg-prompt">$</span> bpr chats get CHT-7</div>
        <div><span class="tg-bright">CHT-7</span>  Design Team   <span class="tg-dim">slack · 5 people · 12 unread</span></div>
        <div class="tg-dim">latest: MSG-4a "Latest invoice attached →"  2d ago</div>
      </Terminal>
    </div>
  </section>

  <section class="feature">
    <div class="container">
      <h2>⇄ Adaptive output — table on a TTY, JSON when piped</h2>
      <p>bpr detects whether stdout is a terminal. A human at a prompt gets a dense, aligned table; the moment output is piped or redirected it becomes clean JSON, with no flag to remember. The pipe itself is the signal — though --json forces it either way.</p>
      <Terminal>
        <div><span class="tg-prompt">$</span> bpr chats list</div>
        <div style="color:#888">ID      NAME           NETWORK    UNREAD</div>
        <div>CHT-7   Design Team    slack          12</div>
        <div>CHT-3   Jane Designer  whatsapp        2</div>
        <div>&nbsp;</div>
        <div><span class="tg-prompt">$</span> bpr chats list | jq length</div>
        <div>2</div>
      </Terminal>
    </div>
  </section>

  <section class="feature">
    <div class="container">
      <h2>⌕ Compact query syntax — filters mixed with words</h2>
      <p>search and count take literal search words alongside compact filters: from:me, has:media|image|video|link|file, is:group|single, and after:/before: accepting a date, an RFC3339 time, or a relative offset like 7d, 2w, or 12h. Results are ranked by relevance, so the most useful match lands first.</p>
      <Terminal variant="green">
        <div><span class="tg-prompt">$</span> bpr messages search "dinner from:me has:image after:7d"</div>
        <div><span class="tg-bright">@1</span>  MSG-8f  CHT-3  you  "dinner pics 🍝"      3d ago  🖼</div>
        <div><span class="tg-bright">@2</span>  MSG-2c  CHT-7  you  "dinner spot tonight?" 6d ago</div>
        <div class="tg-dim">2 messages · ranked by relevance</div>
        <div>&nbsp;</div>
        <div><span class="tg-prompt">$</span> bpr count messages "is:group has:link"</div>
        <div class="tg-bright">47</div>
      </Terminal>
    </div>
  </section>

  <section class="feature">
    <div class="container">
      <h2>! Structured errors — code, hint, exit code</h2>
      <p>Failures aren't a stack trace. Each carries a stable code, a human message, an actionable hint, and a category — and maps to a deterministic exit code, so a script or agent can branch on the failure instead of scraping text.</p>
      <Terminal>
        <div><span class="tg-prompt">$</span> bpr send CHT-99 "hi"</div>
        <div style="color:#e06058">error: no chat matches CHT-99</div>
        <div style="color:#888">  code: chat_not_found</div>
        <div style="color:#888">  hint: run `bpr chats list` to see valid ids</div>
        <div><span class="tg-prompt">$</span> echo $?</div>
        <div>4</div>
      </Terminal>
    </div>
  </section>

  <section class="feature">
    <div class="container">
      <h2>◆ The prime contract — one command to orient</h2>
      <p>bpr prime emits the full agent-orientation document: every command, the id shapes, the output rules, the query grammar, and the error model. Pipe it as JSON straight into a system prompt, and the agent knows the whole surface before its first real call.</p>
      <Terminal variant="green">
        <div><span class="tg-prompt">$</span> bpr prime --json | jq '.commands | keys'</div>
        <div>[</div>
        <div>  "chats", "messages", "count", "send",</div>
        <div>  "open", "pick", "watch", "takeout",</div>
        <div>  "accounts", "contacts", "doctor", "auth"</div>
        <div>]</div>
      </Terminal>
    </div>
  </section>

  <section class="feature">
    <div class="container">
      <h2>◷ Watch without a daemon — pull-style updates</h2>
      <p>Subscribe to a chat, and watch check returns only the messages newer than your last check before advancing a watermark stored in your config. There is no background process: bpr stays strictly one-shot, so a cron job or an agent loop owns the cadence.</p>
      <Terminal variant="green">
        <div><span class="tg-prompt">$</span> bpr watch add CHT-7</div>
        <div class="tg-dim">watching Design Team — watermark set to now</div>
        <div><span class="tg-prompt">$</span> bpr watch check</div>
        <div><span class="tg-bright">CHT-7</span>  2 new</div>
        <div>  MSG-6d  Jane  "ready for review?"   just now</div>
        <div>  MSG-6e  Jane  "ping when you can"   just now</div>
      </Terminal>
    </div>
  </section>

  <section class="feature">
    <div class="container">
      <h2>How it compares</h2>
      <table class="compare-table">
        <thead>
          <tr><th>Capability</th><th>bpr</th><th>Raw Beeper SDK</th><th>Generic chat CLI</th></tr>
        </thead>
        <tbody>
          <tr><td>Stable short ids</td><td>Built in (CHT-/MSG-…)</td><td>Raw Matrix ids</td><td>Varies</td></tr>
          <tr><td>JSON on pipe, table on TTY</td><td>Automatic</td><td>You write the code</td><td>Flag, if any</td></tr>
          <tr><td>Compact query filters</td><td>from:/has:/is:/after:</td><td>—</td><td>Rarely</td></tr>
          <tr><td>Structured errors + exit codes</td><td>code · hint · category</td><td>Go errors</td><td>Text on stderr</td></tr>
          <tr><td>Agent orientation contract</td><td>bpr prime</td><td>—</td><td>—</td></tr>
          <tr><td>Daemonless watch</td><td>Pull-style watermark</td><td>Build it yourself</td><td>Long-running</td></tr>
        </tbody>
      </table>
    </div>
  </section>

  <section class="feature cta">
    <div class="container">
      <h2>Install</h2>
      <pre class="cta-install"><code>go install github.com/doublej/bpr@latest</code></pre>
      <p><a href="https://github.com/doublej/bpr" target="_blank" rel="noopener noreferrer">Read the source on GitHub &rarr;</a></p>
    </div>
  </section>
</main>

<style>
  .container { max-width: var(--container-max-width); margin: 0 auto; padding: 0 var(--container-padding); }
  section { padding: var(--section-padding) 0; }
  .hero { text-align: center; }
  h1 { font-size: 2.4rem; font-weight: 600; letter-spacing: -0.03em; margin-bottom: 1rem; }
  .subtitle { font-size: 1.1rem; color: var(--text-secondary); max-width: 660px; margin: 0 auto; }
  .feature { border-top: 1px solid var(--border); }
  .feature h2 { font-size: 1.5rem; font-weight: 600; margin-bottom: 0.75rem; letter-spacing: -0.01em; }
  .feature p { color: var(--text-secondary); max-width: 700px; margin-bottom: 1.5rem; }
  .compare-table td:nth-child(2) { color: var(--accent); font-weight: 500; }
  .cta { text-align: center; }
  .cta-install { display: inline-block; background: var(--bg-code); color: var(--text-code); padding: 14px 20px; border-radius: 10px; margin-bottom: 1rem; }
  .cta a { color: var(--accent); text-decoration: none; }
</style>
