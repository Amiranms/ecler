import styles from "./InputArea.module.css";

export default function InputArea() {
  return (
    <div className={styles.inputArea}>
      <input
        className={styles.inputForm}
        type="text"
        placeholder="Введите сообщение..."
      />
      <div className={styles.chatButtons}>
        <div className={styles.chatModeButtons}>
          <button className={styles.chatModeButton}>
            <img src="/deepthing-atom.png" />
            DeepThink
          </button>
          <button className={styles.chatModeButton}>
            <img src="/web-button.png" />
            Search
          </button>
          <button className={styles.chatModeButton}>
            <img src="/quiz-button.png" />
            Quiz
          </button>
          <button className={styles.chatModeButton}>
            <img src="/roadmap-button.png" />
            RoadMap
          </button>
        </div>
        <div className={styles.chatControlButtons}>
          <button className={styles.chatControlButton}>
            <img src="/attach-file.png" />{" "}
          </button>
          <button
            className={`${styles.chatControlButton} ${styles.chatControlButtonOutlined}`}
          >
            <img src="/up-arrow.png" />
          </button>
        </div>
      </div>
    </div>
  );
}
