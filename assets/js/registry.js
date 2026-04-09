export const ModuleRegistry = {
  modules: {},
  instances: new Map(), // element -> modules (array of names)
  loading: {},
  cache: new Map(), // name -> Promise for module

  register(name, module) {
    this.modules[name] = {
      ...module,
      count: 0
    };
  },

  async load(name) {
    if (this.modules[name]) {
      return;
    }

    if (this.cache.has(name)) {
      return this.cache.get(name);
    }

    const loadPromise = (async () => {
      try {
        // Fetch via backend bridge which redirects to compiled Vite bundle
        const mod = await import(`/api/js-module?name=${name}`);
        if (mod.default) {
          this.register(name, mod.default);
        } else {
          this.register(name, mod);
        }
      } catch (e) {
        console.error(`Failed to load module ${name}:`, e);
        this.cache.delete(name); // Allow retry on failure
      }
    })();

    this.cache.set(name, loadPromise);
    return loadPromise;
  },

  async mount(el) {
    const names = (el.dataset.modules || "").split(" ").filter(Boolean);

    // Ensure all modules are loaded
    await Promise.all(names.map(name => this.load(name)));

    names.forEach(name => {
      const mod = this.modules[name];
      if (!mod) return;

      mod.count++;

      if (mod.count === 1 && mod.init) {
        mod.init();
      }

      if (mod.mount) {
        mod.mount(el);
      }
    });

    this.instances.set(el, names);
  },

  unmount(el) {
    const names = this.instances.get(el) || [];

    names.forEach(name => {
      const mod = this.modules[name];
      if (!mod) return;

      if (mod.unmount) {
        mod.unmount(el);
      }

      mod.count--;

      if (mod.count === 0 && mod.cleanup) {
        mod.cleanup();
      }
    });

    this.instances.delete(el);
  }
};
