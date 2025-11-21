import styles from "./InputArea.module.css";

export default function ControlButton({ imgSrc, isOutlined = false }) {
  return (
    <button
      className={`${styles.chatControlButton} ${
        isOutlined ? styles.chatControlButtonOutlined : null
      }`}
    >
      <img src={imgSrc} />
    </button>
  );
}
