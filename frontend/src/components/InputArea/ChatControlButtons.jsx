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

export default function ChatControlButtons() {
  return (
    <div className={styles.chatControlButtons}>
      {ControlButtonsList.map((cb) => (
        <ControlButton imgSrc={cb.imgSrc} isOutlined={cb.isOutlined} />
      ))}
    </div>
  );
}
