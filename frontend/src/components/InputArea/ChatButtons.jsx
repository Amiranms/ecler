import styles from "./InputArea.module.css";
import ChatModeButtons from "./ChatModeButtons";
import ChatControlButtons from "./ChatControlButtons";

export default function ChatButtons({ onSend }) {
  return (
    <div className={styles.chatButtons}>
      <ChatModeButtons />
      <ChatControlButtons onSend={onSend} />
    </div>
  );
}
