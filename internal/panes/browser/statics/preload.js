const report = () => {
  window.mygo.call('PageMethods.URLChanged', location.href).catch(() => {});
};

addEventListener('hashchange', report);
addEventListener('popstate', report);

for (const name of ['pushState', 'replaceState']) {
  const original = history[name];
  history[name] = function (...args) {
    const result = original.apply(this, args);
    report();
    return result;
  };
}
