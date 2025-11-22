import styles from "./InputArea.module.css";
import ControlButton from "./ControlButton";

const ControlButtonsList = [
  {
    imgSrc: "/attach-file.png",
    isOutlined: false,
  },
  {
    imgSrc: "/up-arrow.png",
    isOutlined: true,
  },
];

export default function ChatControlButtons({ onSend }) {
  const cb = ControlButtonsList;
  return (
    <div className={styles.chatControlButtons}>
      <ControlButton imgSrc={cb[0].imgSrc} isOutlined={cb[0].isOutlined} />
      {/* TODO: replace with speciffic send button here */}
      <ControlButton
        imgSrc={cb[1].imgSrc}
        isOutlined={cb[1].isOutlined}
        onSend={onSend}
      />
    </div>
  );
}
