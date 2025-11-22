import styles from "./MessagesArea.module.css";
import TeamMember from "../ChatSideBar/TeamMember";
import Message from "./Message";

const MockedMessages = [
  {
    avatarSrc: "/avatar1.png",
    messageContent: `Lorem ipsum, dolor sit amet consectetur adipisicing elit. Sunt, mollitia
        sint. Amet cupiditate aliquam veritatis accusamus eum totam consectetur
        magnam officia a dignissimos, earum neque numquam obcaecati voluptas
        saepe laboriosam? Lorem ipsum, dolor sit amet consectetur adipisicing
        elit. Sunt, mollitia sint. Amet cupiditate aliquam veritatis accusamus
        eum totam consectetur magnam officia a dignissimos, earum neque numquam
        obcaecati voluptas saepe laboriosam?`,
  },
  {
    avatarSrc: "/avatar2.png",
    messageContent: `Lorem, ipsum dolor sit amet consectetur adipisicing elit. Eligendi nam
        reiciendis laudantium voluptatum! Omnis porro possimus fugit nam impedit
        inventore blanditiis veniam nulla, corporis dolor incidunt, facilis
        sapiente eaque. Dicta.`,
  },
];

export default function MessagesArea({ messages }) {
  return (
    <div className={styles.MessagesArea}>
      {messages.map((mm, index) => (
        <Message key={index} avatarSrc={mm.avatarSrc}>
          {mm.messageContent}
        </Message>
      ))}
    </div>
  );
}
