import Alpine from "alpinejs";

document.addEventListener("alpine:init", () => {
  const audioObj = new Audio();

  Alpine.store("player", {
    isPlaying: false,
    currentSongId: null,
    currentSong: null,
    currentArtistId: null,
    currentArtistName: null,
    progress: 0,
    audioObj: audioObj,

    init() {
      audioObj.addEventListener("timeupdate", () => {
        if (audioObj.duration) {
          this.progress = (audioObj.currentTime / audioObj.duration) * 100;
        }
      });
      audioObj.addEventListener("ended", () => {
        this.isPlaying = false;
        this.progress = 0;
      });
      audioObj.addEventListener("play", () => {
        this.isPlaying = true;
      });
      audioObj.addEventListener("pause", () => {
        this.isPlaying = false;
      });
    },

    playSong(songId, songName, artistId = null, artistName = null) {
      if (this.currentSongId === songId && !this.isPlaying) {
        this.togglePlay();
        return;
      }

      this.currentSongId = songId;
      this.currentSong = songName;
      this.currentArtistId = artistId;
      this.currentArtistName = artistName;

      this.audioObj.src = `/api/stream/${songId}`;
      this.audioObj.play().catch((e) => console.error("Playback failed: ", e));
      this.isPlaying = true;
    },

    togglePlay() {
      if (!this.currentSongId) return;
      if (this.isPlaying) {
        this.audioObj.pause();
      } else {
        this.audioObj
          .play()
          .catch((e) => console.error("Playback failed: ", e));
      }
    },

    seek(percent) {
      if (this.audioObj.duration) {
        this.audioObj.currentTime = (percent / 100) * this.audioObj.duration;
      }
    },
  });
});
