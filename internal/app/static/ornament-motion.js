document.querySelectorAll(".siger-tapis-band").forEach((band) => {
  band.addEventListener("pointerenter", () => {
    band.getAnimations().forEach((animation) => animation.updatePlaybackRate(0.35));
  });

  band.addEventListener("pointerleave", () => {
    band.getAnimations().forEach((animation) => animation.updatePlaybackRate(1));
  });
});
