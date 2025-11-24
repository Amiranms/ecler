import styles from "./InputArea.module.css";

export default function ControlButton({
  avatarUrl,
  onSend = () => {
    console.log("press");
  },
  isOutlined = false,
}) {
  return (
    <button
      className={`${styles.chatControlButton} ${
        isOutlined ? styles.chatControlButtonOutlined : null
      }`}
      onClick={onSend}
    >
      <img src={avatarUrl} />
    </button>
  );
}
