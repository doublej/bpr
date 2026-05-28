<script lang="ts">
  const repoUrl = 'https://github.com/jurrejan/bpr';
  const installCommand = 'git clone https://github.com/jurrejan/bpr.git && cd bpr && just build-release';

  const features = [
    {
      title: 'Stable IDs',
      description:
        'CHT-, MSG-, ACC-, USR- ids stay constant across runs and pipe straight back into the next command. No raw Matrix id ever reaches the agent.'
    },
    {
      title: 'Adaptive Output',
      description:
        'Dense, human-readable tables on a TTY; clean JSON the moment output is piped. The same command serves people and machines.'
    },
    {
      title: 'Structured Errors',
      description:
        'Every failure carries a code, message, hint, category, and retryable flag, so an agent can recover instead of guessing.'
    },
    {
      title: 'One-Shot Prime',
      description:
        'bpr prime prints the full agent contract — commands, id scheme, output rules, error shapes — in a single call.'
    },
    {
      title: 'Compact Queries',
      description:
        'Mix literal words with from:, has:, is:, and after:/before: filters, with mechanical Jaccard relevance ranking.'
    },
    {
      title: 'Positional Refs',
      description:
        'The last list or search is addressable as @1..@N and @last — re-expand any saved result without copying ids around.'
    }
  ];

  const steps = [
    {
      title: 'Build the binary',
      description: 'Compile a stripped release binary into bin/bpr. Requires Go 1.24+.',
      code: 'just build-release'
    },
    {
      title: 'Set your token',
      description:
        'Beeper Desktop must be running locally. bpr prime shows whether the token is detected.',
      code: 'export BEEPER_ACCESS_TOKEN=…'
    },
    {
      title: 'Prime the agent',
      description: 'Print the full agent contract — the one call an agent makes before anything else.',
      code: 'bin/bpr prime'
    },
    {
      title: 'List your chats',
      description: 'Dense table on a TTY, JSON when piped. Pipe to jq for machine output.',
      code: 'bin/bpr chats list | jq'
    }
  ];

  let copied = $state(false);

  function copyInstall() {
    navigator.clipboard.writeText(installCommand);
    copied = true;
    setTimeout(() => (copied = false), 2000);
  }
</script>

<header class="hero">
  <div class="container">
    <h1>bpr</h1>
    <p class="tagline">Better Beeper CLI for Agents</p>
    <p class="description">
      A Beeper Desktop CLI built for LLM agents: short stable ids, output that switches to JSON when
      piped, structured errors with hints, and a one-shot prime contract.
    </p>
  </div>
</header>

<main>
  <section class="install">
    <div class="container">
      <div class="install-inner">
        <p class="install-label">Install from source</p>
        <div class="install-box">
          <code><span class="prompt" aria-hidden="true">$</span>{installCommand}</code>
          <button onclick={copyInstall} aria-label="Copy install command">
            {copied ? 'Copied' : 'Copy'}
          </button>
        </div>
      </div>
    </div>
  </section>

  <section class="features">
    <div class="container">
      <h2>Features</h2>
      <div class="grid">
        {#each features as feature, i}
          <article class="feature-card" style="animation-delay: {i * 120}ms">
            <h3>{feature.title}</h3>
            <p>{feature.description}</p>
          </article>
        {/each}
      </div>
    </div>
  </section>

  <section class="getting-started">
    <div class="container">
      <h2>Getting Started</h2>
      <div class="steps">
        {#each steps as step, i}
          <div class="step" style="animation-delay: {i * 120}ms">
            <div class="step-number">{i + 1}</div>
            <div class="step-content">
              <h3>{step.title}</h3>
              <p>{step.description}</p>
              <pre><code>{step.code}</code></pre>
            </div>
          </div>
        {/each}
      </div>
    </div>
  </section>
</main>

<footer>
  <div class="container">
    <p>
      <a href={repoUrl} target="_blank" rel="noopener noreferrer">GitHub</a>
      <span class="dot">•</span>
      <a href="{repoUrl}/blob/main/README.md" target="_blank" rel="noopener noreferrer">Docs</a>
    </p>
  </div>
</footer>

<style>
  .hero {
    padding: calc(var(--section-padding) * 1.5) var(--container-padding) var(--section-padding);
    text-align: center;
    animation: fadeSlideUp 0.5s ease-out forwards;
  }

  h1 {
    font-size: 3rem;
    font-weight: 600;
    letter-spacing: -0.04em;
    margin-bottom: 0.5rem;
  }

  .tagline {
    font-size: 1.25rem;
    color: var(--text-tertiary);
    margin-bottom: 1.5rem;
  }

  .description {
    font-size: 1.1rem;
    color: var(--text-secondary);
    max-width: 640px;
    margin: 0 auto;
  }

  .install {
    padding: 0 var(--container-padding) var(--section-padding);
    animation: fadeSlideUp 0.5s ease-out 0.2s forwards;
    opacity: 0;
  }

  .install-inner {
    max-width: 720px;
    margin: 0 auto;
  }

  .install-label {
    font-size: 0.95rem;
    font-weight: 500;
    color: var(--text-tertiary);
    margin-bottom: 8px;
  }

  .install-box {
    display: flex;
    align-items: flex-start;
    gap: 12px;
    background: var(--bg-secondary);
    border: 1px solid var(--border);
    border-radius: 8px;
    padding: 14px 14px 14px 18px;
  }

  .install-box code {
    flex: 1;
    font-size: 0.95rem;
    line-height: 1.5;
    color: var(--text-primary);
    white-space: pre-wrap;
    word-break: break-word;
    padding-top: 5px;
  }

  .install-box .prompt {
    color: var(--text-tertiary);
    user-select: none;
    margin-right: 0.5ch;
  }

  .install-box button {
    flex-shrink: 0;
    background: var(--accent);
    color: #fff;
    border: none;
    border-radius: 6px;
    padding: 10px 18px;
    font-family: 'Instrument Sans', sans-serif;
    font-size: 0.9rem;
    font-weight: 500;
    cursor: pointer;
    min-height: 44px;
    transition: opacity 0.2s ease;
  }

  .install-box button:hover {
    opacity: 0.85;
  }

  .features,
  .getting-started {
    padding: var(--section-padding) var(--container-padding);
  }

  .grid {
    display: grid;
    grid-template-columns: repeat(3, 1fr);
    gap: var(--grid-gap);
  }

  .feature-card {
    background: var(--bg-secondary);
    padding: 24px;
    border: 1px solid var(--border);
    border-radius: 8px;
    animation: fadeSlideUp 0.5s ease-out forwards;
    opacity: 0;
  }

  .feature-card h3 {
    font-size: 1.15rem;
    font-weight: 600;
    margin-bottom: 0.5rem;
  }

  .feature-card p {
    font-size: 1rem;
    color: var(--text-secondary);
  }

  .steps {
    display: flex;
    flex-direction: column;
    gap: 20px;
    max-width: 820px;
  }

  .step {
    display: flex;
    gap: 18px;
    animation: fadeSlideUp 0.5s ease-out forwards;
    opacity: 0;
  }

  .step-number {
    flex-shrink: 0;
    width: 36px;
    height: 36px;
    border-radius: 50%;
    background: var(--accent);
    color: #fff;
    display: flex;
    align-items: center;
    justify-content: center;
    font-weight: 600;
    font-size: 1rem;
  }

  .step-content {
    flex: 1;
  }

  .step-content h3 {
    font-size: 1.15rem;
    font-weight: 600;
    margin-bottom: 0.25rem;
  }

  .step-content p {
    color: var(--text-secondary);
    font-size: 1rem;
    margin-bottom: 0.75rem;
  }

  footer {
    padding: var(--section-padding) var(--container-padding);
    text-align: center;
    border-top: 1px solid var(--border);
    color: var(--text-tertiary);
  }

  footer .dot {
    margin: 0 8px;
    color: var(--text-tertiary);
  }

  @media (max-width: 1000px) {
    .grid {
      grid-template-columns: repeat(2, 1fr);
    }
  }

  @media (max-width: 700px) {
    h1 {
      font-size: 2.25rem;
    }
    .grid {
      grid-template-columns: 1fr;
    }
    .install-box {
      flex-direction: column;
      align-items: stretch;
      padding: 12px;
    }
    .install-box button {
      width: 100%;
    }
  }
</style>
