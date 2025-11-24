import styles from "./InputArea.module.css";
import ControlButton from "./ControlButton";

const ControlButtonsList = [
  {
    avatarUrl: "/attach-file.png",
    isOutlined: false,
  },
  {
    avatarUrl: "/up-arrow.png",
    isOutlined: true,
  },
];

export default function ChatControlButtons({ onSend }) {
  const cb = ControlButtonsList;
  return (
    <div className={styles.chatControlButtons}>
      <ControlButton avatarUrl={cb[0].avatarUrl} isOutlined={cb[0].isOutlined} />
      {/* TODO: replace with speciffic send button here */}
      <ControlButton
        avatarUrl={cb[1].avatarUrl}
        isOutlined={cb[1].isOutlined}
        onSend={onSend}
      />
    </div>
  );
}
